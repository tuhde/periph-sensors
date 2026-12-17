//! Full-stage source interfaces: [`Vector3Source`] and [`ImageSource`].
//! See `specs/source_interface.md`.

use core::cell::RefCell;

use crate::errors::ErrorCode;
use crate::model::{Quality, Quantity, Reading, Real, Value};
use crate::source::Sensor;

/// A source whose `read()` returns one [`Reading`] with a 3-vector value.
pub trait Vector3Source {
    /// The quantity of the readings.
    fn quantity(&self) -> Quantity;
    /// The channel of the readings.
    fn channel(&self) -> &'static str {
        ""
    }
    /// Read once. A measurement failure gives an `Error` reading.
    fn read(&mut self) -> Reading<[Real; 3]>;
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

/// One vector channel of a [`Sensor`]. Created by
/// [`SensorCell::vector_channel`](crate::SensorCell::vector_channel).
pub struct VectorChannel<'a, S> {
    sensor: &'a RefCell<S>,
    index: usize,
    quantity: Quantity,
    channel: &'static str,
}

impl<'a, S> VectorChannel<'a, S> {
    pub(crate) fn new(
        sensor: &'a RefCell<S>,
        index: usize,
        quantity: Quantity,
        channel: &'static str,
    ) -> Self {
        Self {
            sensor,
            index,
            quantity,
            channel,
        }
    }
}

impl<S: Sensor> Vector3Source for VectorChannel<'_, S> {
    fn quantity(&self) -> Quantity {
        self.quantity
    }
    fn channel(&self) -> &'static str {
        self.channel
    }
    fn read(&mut self) -> Reading<[Real; 3]> {
        self.sensor.borrow_mut().read()[self.index].map(Value::vector)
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

/// One image. The pixels are borrowed from the source.
#[derive(Debug)]
pub struct ImageReading<'a> {
    /// Row-major values in the unit of `quantity`; all NaN when `quality` is `Error`.
    pub pixels: &'a [Real],
    /// What was measured.
    pub quantity: Quantity,
    /// The channel.
    pub channel: &'static str,
    /// Monotonic milliseconds at acquisition.
    pub t_ms: u32,
    /// Quality of the image.
    pub quality: Quality,
    /// Set when `quality` is `Error`.
    pub error: Option<ErrorCode>,
}

/// A source whose `read()` returns one row-major image.
pub trait ImageSource {
    /// The quantity of the pixels.
    fn quantity(&self) -> Quantity;
    /// The channel of the images.
    fn channel(&self) -> &'static str {
        ""
    }
    /// Pixels per row.
    fn width(&self) -> usize;
    /// Number of rows.
    fn height(&self) -> usize;
    /// Read once. A measurement failure gives an `Error` reading.
    fn read(&mut self) -> ImageReading<'_>;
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
