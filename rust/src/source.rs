//! Source traits, channels of a sensor and the mock source. See `specs/source_interface.md`.

use core::cell::RefCell;

use crate::errors::{ConfigError, ErrorCode};
use crate::model::{ticks_add, Quantity, Reading, Real, Value};

/// Largest number of readings one sensor delivers per measurement.
pub const MAX_READINGS: usize = 10;

/// A source whose `read()` returns a single scalar [`Reading`].
pub trait ScalarSource {
    /// The quantity of the readings.
    fn quantity(&self) -> Quantity;
    /// The channel of the readings.
    fn channel(&self) -> &'static str {
        ""
    }
    /// Read once. A measurement failure gives an `Error` reading.
    fn read(&mut self) -> Reading;
    /// Start a measurement. No-op by default.
    fn trigger(&mut self) {}
    /// True if `read()` would not wait.
    fn is_ready(&mut self) -> bool {
        true
    }
    /// Shortest time between two measurements in seconds; 0 if unrestricted.
    fn min_interval(&self) -> f64 {
        0.0
    }
    /// Release the source. Does not close the connection.
    fn close(&mut self) {}
}

impl<T: ScalarSource + ?Sized> ScalarSource for &mut T {
    fn quantity(&self) -> Quantity {
        (**self).quantity()
    }
    fn channel(&self) -> &'static str {
        (**self).channel()
    }
    fn read(&mut self) -> Reading {
        (**self).read()
    }
    fn trigger(&mut self) {
        (**self).trigger()
    }
    fn is_ready(&mut self) -> bool {
        (**self).is_ready()
    }
    fn min_interval(&self) -> f64 {
        (**self).min_interval()
    }
    fn close(&mut self) {
        (**self).close()
    }
}

/// A device that delivers one or more readings per measurement.
pub trait Sensor {
    /// The (quantity, channel) pairs `read()` delivers, in its order. At most [`MAX_READINGS`].
    fn quantities(&self) -> &[(Quantity, &'static str)];
    /// The readings, measuring first if a measurement is needed. A measurement failure gives
    /// one `Error` reading per entry of `quantities()`.
    fn read(&mut self) -> &[Reading<Value>];
    /// Start a measurement. No-op by default.
    fn trigger(&mut self) {}
    /// True if `read()` would not wait.
    fn is_ready(&mut self) -> bool {
        true
    }
    /// Shortest time between two measurements in seconds; 0 if unrestricted.
    fn min_interval(&self) -> f64 {
        0.0
    }
    /// Release the source. Does not close the connection.
    fn close(&mut self) {}
}

impl<T: Sensor + ?Sized> Sensor for &mut T {
    fn quantities(&self) -> &[(Quantity, &'static str)] {
        (**self).quantities()
    }
    fn read(&mut self) -> &[Reading<Value>] {
        (**self).read()
    }
    fn trigger(&mut self) {
        (**self).trigger()
    }
    fn is_ready(&mut self) -> bool {
        (**self).is_ready()
    }
    fn min_interval(&self) -> f64 {
        (**self).min_interval()
    }
    fn close(&mut self) {
        (**self).close()
    }
}

pub(crate) fn find<S: Sensor + ?Sized>(
    sensor: &S,
    quantity: Quantity,
    channel: &str,
) -> Result<(usize, &'static str), ConfigError> {
    sensor
        .quantities()
        .iter()
        .enumerate()
        .find(|(_, (q, c))| *q == quantity && *c == channel)
        .map(|(i, (_, c))| (i, *c))
        .ok_or(ConfigError("sensor does not provide this channel"))
}

/// Channels of a sensor. They share the sensor, and with it the measurement, through a
/// [`RefCell`].
pub trait SensorCell<S: Sensor> {
    /// A source for one scalar (quantity, channel). Fails if the sensor does not provide it.
    fn channel(
        &self,
        quantity: Quantity,
        channel: &str,
    ) -> Result<ScalarChannel<'_, S>, ConfigError>;

    /// A source for one vector (quantity, channel). Fails if the sensor does not provide it.
    #[cfg(feature = "full")]
    fn vector_channel(
        &self,
        quantity: Quantity,
        channel: &str,
    ) -> Result<crate::source_full::VectorChannel<'_, S>, ConfigError>;
}

impl<S: Sensor> SensorCell<S> for RefCell<S> {
    fn channel(
        &self,
        quantity: Quantity,
        channel: &str,
    ) -> Result<ScalarChannel<'_, S>, ConfigError> {
        let (index, channel) = find(&*self.borrow(), quantity, channel)?;
        if quantity.is_vector() {
            return Err(ConfigError("vector quantity: use vector_channel()"));
        }
        Ok(ScalarChannel {
            sensor: self,
            index,
            quantity,
            channel,
        })
    }

    #[cfg(feature = "full")]
    fn vector_channel(
        &self,
        quantity: Quantity,
        channel: &str,
    ) -> Result<crate::source_full::VectorChannel<'_, S>, ConfigError> {
        let (index, channel) = find(&*self.borrow(), quantity, channel)?;
        if !quantity.is_vector() {
            return Err(ConfigError("scalar quantity: use channel()"));
        }
        Ok(crate::source_full::VectorChannel::new(
            self, index, quantity, channel,
        ))
    }
}

/// One scalar channel of a [`Sensor`]. Created by [`SensorCell::channel`].
pub struct ScalarChannel<'a, S> {
    sensor: &'a RefCell<S>,
    index: usize,
    quantity: Quantity,
    channel: &'static str,
}

impl<S: Sensor> ScalarSource for ScalarChannel<'_, S> {
    fn quantity(&self) -> Quantity {
        self.quantity
    }
    fn channel(&self) -> &'static str {
        self.channel
    }
    fn read(&mut self) -> Reading {
        self.sensor.borrow_mut().read()[self.index].map(Value::scalar)
    }
    fn trigger(&mut self) {
        self.sensor.borrow_mut().trigger()
    }
    fn is_ready(&mut self) -> bool {
        self.sensor.borrow_mut().is_ready()
    }
    fn min_interval(&self) -> f64 {
        self.sensor.borrow().min_interval()
    }
    fn close(&mut self) {
        self.sensor.borrow_mut().close()
    }
}

/// One entry of a [`MockSource`]: a value or an error.
pub type MockValue = Result<Real, ErrorCode>;

/// A [`ScalarSource`] that replays given values, with a caller-controlled clock.
pub struct MockSource<'a> {
    quantity: Quantity,
    channel: &'static str,
    values: &'a [MockValue],
    index: usize,
    now: u32,
}

impl<'a> MockSource<'a> {
    /// A source that returns `values` in order, then `NotReady`.
    pub fn new(quantity: Quantity, values: &'a [MockValue]) -> Self {
        Self {
            quantity,
            channel: "",
            values,
            index: 0,
            now: 0,
        }
    }

    /// The same source with another channel.
    pub fn with_channel(mut self, channel: &'static str) -> Self {
        self.channel = channel;
        self
    }

    /// Current clock value in ms; starts at 0.
    pub fn now(&self) -> u32 {
        self.now
    }

    /// Move the clock forward by `ms`.
    pub fn advance(&mut self, ms: u32) {
        self.now = ticks_add(self.now, ms as i32);
    }
}

impl ScalarSource for MockSource<'_> {
    fn quantity(&self) -> Quantity {
        self.quantity
    }
    fn channel(&self) -> &'static str {
        self.channel
    }
    fn read(&mut self) -> Reading {
        let entry = match self.values.get(self.index) {
            Some(entry) => {
                self.index += 1;
                *entry
            }
            None => Err(ErrorCode::NotReady),
        };
        match entry {
            Ok(v) => Reading::new(v, self.quantity, self.channel, self.now),
            Err(code) => Reading::<Real>::failure(self.quantity, self.channel, self.now, code),
        }
    }
}
