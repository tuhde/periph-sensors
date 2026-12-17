//! Sources for the periph chip drivers, one `<Chip>Source` per chip. See `specs/adapters.md`.
//!
//! Every source is a [`ChipSource`] and is constructed in one of three ways:
//!
//! - `new(bus, driver arguments..., clock)` constructs the driver,
//! - `from_driver(driver, clock)` wraps an existing driver that needs nothing else,
//! - `from_parts(driver, delay, clock)` wraps an existing driver that takes a delay provider
//!   on every read.
//!
//! `clock` is a [`Clock`]: a closure returning milliseconds, or `StdClock`.

use crate::errors::ErrorCode;
use crate::model::{Clock, Quality, Quantity, Reading, Real, Value};
use crate::source::Sensor;

/// What a measurement yields: one value per quantity and the quality of those that are finite.
pub type Measured<const N: usize> = Result<([Value; N], Quality), ErrorCode>;

/// How one chip is measured. Implemented by the marker types of the sources in this module.
pub trait Chip<D, S, const N: usize> {
    /// The (quantity, channel) pairs of a measurement.
    const QUANTITIES: [(Quantity, &'static str); N];
    /// Shortest time between two measurements in ms.
    const MIN_INTERVAL_MS: u32;
    /// Called once when the source is created.
    fn start(_state: &mut S, _now_ms: u32) {}
    /// Perform one measurement and convert it to SI.
    fn measure(driver: &mut D, state: &mut S, now_ms: u32) -> Measured<N>;
}

/// A [`Sensor`] on top of a periph driver `D`. `S` is what the source keeps besides the driver,
/// usually a delay provider or `()`.
///
/// Use the aliases, for example [`humidity::Sht31Source`].
pub struct ChipSource<M, D, S, C, const N: usize> {
    driver: D,
    state: S,
    clock: C,
    readings: [Reading<Value>; N],
    measured_at: Option<u32>,
    chip: core::marker::PhantomData<M>,
}

impl<M: Chip<D, S, N>, D, S, C: Clock, const N: usize> ChipSource<M, D, S, C, N> {
    /// Wrap an existing driver together with the delay provider it is read with.
    pub fn from_parts(driver: D, mut state: S, clock: C) -> Self {
        M::start(&mut state, clock.now_ms());
        Self {
            driver,
            state,
            clock,
            readings: [Reading::new(Value::Scalar(0.0), Quantity::Temperature, "", 0); N],
            measured_at: None,
            chip: core::marker::PhantomData,
        }
    }

    /// Wrap an existing driver.
    pub fn from_driver(driver: D, clock: C) -> Self
    where
        S: Default,
    {
        Self::from_parts(driver, S::default(), clock)
    }

    /// The periph driver.
    pub fn driver_mut(&mut self) -> &mut D {
        &mut self.driver
    }
}

impl<M: Chip<D, S, N>, D, S, C: Clock, const N: usize> Sensor for ChipSource<M, D, S, C, N> {
    fn quantities(&self) -> &[(Quantity, &'static str)] {
        &M::QUANTITIES
    }

    fn read(&mut self) -> &[Reading<Value>] {
        let now = self.clock.now_ms();
        if let Some(at) = self.measured_at {
            // A negative age wraps to a large one and measures again.
            if now.wrapping_sub(at) < M::MIN_INTERVAL_MS {
                return &self.readings;
            }
        }
        let measured = M::measure(&mut self.driver, &mut self.state, now);
        for (i, (quantity, channel)) in M::QUANTITIES.iter().copied().enumerate() {
            self.readings[i] = match &measured {
                Err(code) => Reading::<Value>::failure(quantity, channel, now, *code),
                Ok((values, quality)) => {
                    let value = values[i];
                    let nan = match value {
                        Value::Scalar(v) => v.is_nan(),
                        Value::Vector(v) => v.iter().any(|a| a.is_nan()),
                    };
                    if nan {
                        Reading::<Value>::failure(quantity, channel, now, ErrorCode::Range)
                    } else {
                        Reading {
                            quality: *quality,
                            ..Reading::new(value, quantity, channel, now)
                        }
                    }
                }
            };
        }
        self.measured_at = Some(now);
        &self.readings
    }

    fn min_interval(&self) -> f64 {
        f64::from(M::MIN_INTERVAL_MS) / 1000.0
    }
}

// Conversions of driver results to SI.
fn si(v: f32) -> Value {
    Value::Scalar(Real::from(v))
}
fn scaled(v: f32, scale: Real) -> Value {
    Value::Scalar(Real::from(v) * scale)
}
fn celsius(v: f32) -> Value {
    Value::Scalar(Real::from(v) + 273.15)
}
fn percent(v: f32) -> Value {
    scaled(v, 0.01)
}
fn hpa(v: f32) -> Value {
    scaled(v, 100.0)
}
fn ppm(v: f32) -> Value {
    scaled(v, 1e-6)
}
fn ppb(v: f32) -> Value {
    scaled(v, 1e-9)
}
fn ug_m3(v: f32) -> Value {
    scaled(v, 1e-9)
}
fn vector(v: (f32, f32, f32), scale: Real) -> Value {
    Value::Vector([
        Real::from(v.0) * scale,
        Real::from(v.1) * scale,
        Real::from(v.2) * scale,
    ])
}
const G: Real = 9.80665;
const DPS: Real = (core::f64::consts::PI / 180.0) as Real;
const UT: Real = 1e-6;

/// Any error of a driver that can only fail on the bus.
fn bus<E>(_: E) -> ErrorCode {
    ErrorCode::Bus
}

/// Declare a source type: its marker, alias and measurement.
macro_rules! source {
    (
        $(#[$doc:meta])*
        $name:ident<$($gen:ident: $bound:path),*> = $marker:ident($drv:ty, $state:ty);
        interval_ms: $interval:literal,
        quantities: [$(($q:ident, $c:literal)),+ $(,)?],
        measure: |$d:ident, $s:ident, $t:pat_param| $body:block
    ) => {
        #[doc(hidden)]
        pub struct $marker;

        $(#[$doc])*
        pub type $name<$($gen,)* C> =
            $crate::adapters::ChipSource<$marker, $drv, $state, C, { [$($c),+].len() }>;

        impl<$($gen: $bound),*> $crate::adapters::Chip<$drv, $state, { [$($c),+].len() }>
            for $marker
        {
            const QUANTITIES: [($crate::Quantity, &'static str); [$($c),+].len()] =
                [$(($crate::Quantity::$q, $c)),+];
            const MIN_INTERVAL_MS: u32 = $interval;

            fn measure(
                $d: &mut $drv,
                $s: &mut $state,
                $t: u32,
            ) -> $crate::adapters::Measured<{ [$($c),+].len() }> {
                $body
            }
        }
    };
}

/// Declare the `new()` of a source type.
macro_rules! new {
    (
        $marker:ident<$($gen:ident: $bound:path),*>($drv:ty, $state:ty, $n:literal) -> $err:ty;
        ($($arg:ident: $ty:ty),*) $body:block
    ) => {
        impl<$($gen: $bound,)* C: $crate::Clock>
            $crate::adapters::ChipSource<$marker, $drv, $state, C, $n>
        {
            /// Construct the periph driver and the source on top of it.
            #[allow(unused_mut)]
            pub fn new($(mut $arg: $ty,)* clock: C) -> Result<Self, $err> {
                let (driver, state): ($drv, $state) = $body;
                Ok(Self::from_parts(driver, state, clock))
            }
        }
    };
}

pub mod accelerometer;
pub mod environmental;
pub mod gas;
pub mod gyroscope;
pub mod humidity;
pub mod imu;
pub mod light;
pub mod magnetometer;
pub mod power;
pub mod pressure;
pub mod temperature;
pub mod tof;
