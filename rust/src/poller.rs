//! Minimal-stage composite: pollers. See `specs/composite.md`.

use crate::errors::{require, ConfigError};
use crate::model::{ticks_add, ticks_diff, Clock, Quantity, Reading, Sleep, Value};
use crate::source::{ScalarSource, Sensor, MAX_READINGS};

/// Period in ms. The absolute 0.001 ms keeps binary rounding from adding a whole millisecond.
pub(crate) fn period_ms(period_s: f64, min_interval: f64) -> Result<i32, ConfigError> {
    require(period_s > 0.0, "period_s must be > 0")?;
    let x = 1000.0 * period_s.max(min_interval) - 0.001;
    require(
        x <= f64::from(i32::MAX),
        "period_s is too long for a 32-bit millisecond clock",
    )?;
    // ceil(), which core does not have.
    let t = x as i32;
    let p = if f64::from(t) < x { t + 1 } else { t };
    Ok(p.max(1))
}

struct Slots<C, S> {
    clock: C,
    sleep: S,
    p: i32,
    due: u32,
    started: bool,
}

impl<C: Clock, S: Sleep> Slots<C, S> {
    fn wait(&mut self) {
        if !self.started {
            self.due = self.clock.now_ms();
            self.started = true;
            return;
        }
        self.due = ticks_add(self.due, self.p);
        let late = ticks_diff(self.clock.now_ms(), self.due);
        if late < 0 {
            self.sleep.sleep_ms(late.unsigned_abs());
        } else if late >= self.p {
            self.due = ticks_add(self.due, late / self.p * self.p);
        }
    }
}

/// Reads a [`ScalarSource`] at a fixed, drift-free period. An endless [`Iterator`].
pub struct Poller<T, C, S> {
    source: T,
    slots: Slots<C, S>,
}

impl<T: ScalarSource, C: Clock, S: Sleep> Poller<T, C, S> {
    /// Poll `source` every `period_s` seconds, or every `source.min_interval()` if that is
    /// longer. The clock is first read by the first `next()`.
    pub fn new(source: T, period_s: f64, clock: C, sleep: S) -> Result<Self, ConfigError> {
        let p = period_ms(period_s, source.min_interval())?;
        Ok(Self {
            source,
            slots: Slots {
                clock,
                sleep,
                p,
                due: 0,
                started: false,
            },
        })
    }

    /// The polled source.
    pub fn source_mut(&mut self) -> &mut T {
        &mut self.source
    }
}

impl<T: ScalarSource, C: Clock, S: Sleep> Iterator for Poller<T, C, S> {
    type Item = Reading;

    fn next(&mut self) -> Option<Reading> {
        self.slots.wait();
        Some(self.source.read())
    }
}

/// Reads a [`Sensor`] at a fixed, drift-free period. An endless [`Iterator`] that yields all
/// readings of a measurement one by one before the next slot starts.
pub struct SensorPoller<T, C, S> {
    sensor: T,
    slots: Slots<C, S>,
    buffer: [Reading<Value>; MAX_READINGS],
    index: usize,
    count: usize,
}

impl<T: Sensor, C: Clock, S: Sleep> SensorPoller<T, C, S> {
    /// Poll `sensor` every `period_s` seconds, or every `sensor.min_interval()` if that is
    /// longer.
    pub fn new(sensor: T, period_s: f64, clock: C, sleep: S) -> Result<Self, ConfigError> {
        let p = period_ms(period_s, sensor.min_interval())?;
        let n = sensor.quantities().len();
        require(
            (1..=MAX_READINGS).contains(&n),
            "a sensor delivers 1..=MAX_READINGS readings",
        )?;
        Ok(Self {
            sensor,
            slots: Slots {
                clock,
                sleep,
                p,
                due: 0,
                started: false,
            },
            buffer: [Reading::new(Value::Scalar(0.0), Quantity::Temperature, "", 0); MAX_READINGS],
            index: 0,
            count: 0,
        })
    }

    /// The polled sensor.
    pub fn sensor_mut(&mut self) -> &mut T {
        &mut self.sensor
    }
}

impl<T: Sensor, C: Clock, S: Sleep> Iterator for SensorPoller<T, C, S> {
    type Item = Reading<Value>;

    fn next(&mut self) -> Option<Reading<Value>> {
        while self.index == self.count {
            self.slots.wait();
            let readings = self.sensor.read();
            self.count = readings.len().min(MAX_READINGS);
            self.buffer[..self.count].copy_from_slice(&readings[..self.count]);
            self.index = 0;
        }
        self.index += 1;
        Some(self.buffer[self.index - 1])
    }
}
