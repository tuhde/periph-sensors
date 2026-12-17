//! Quantities, readings, quality flags, time helpers and display unit helpers.
//! See `specs/data_model.md`.

use crate::errors::ErrorCode;

/// Type of all measured values: `f64`, or `f32` with the `float32` feature.
#[cfg(not(feature = "float32"))]
pub type Real = f64;
/// Type of all measured values: `f64`, or `f32` with the `float32` feature.
#[cfg(feature = "float32")]
pub type Real = f32;

/// Physical quantities. Values are always in the SI unit given here.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Quantity {
    /// K
    Temperature,
    /// ratio 0..1
    HumidityRel,
    /// Pa
    Pressure,
    /// lx
    Illuminance,
    /// W/m²
    Irradiance,
    /// m/s², vector
    Acceleration,
    /// rad/s, vector
    AngularRate,
    /// T, vector
    MagneticFlux,
    /// m
    Distance,
    /// V
    Voltage,
    /// A
    Current,
    /// W
    Power,
    /// J
    Energy,
    /// mol/mol
    Co2,
    /// mol/mol
    Tvoc,
    /// kg/m³
    TvocMass,
    /// kg/m³
    PmMass,
    /// ratio 0..1
    ChargeState,
}

impl Quantity {
    /// True for the quantities whose value is a 3-vector.
    pub const fn is_vector(self) -> bool {
        matches!(
            self,
            Self::Acceleration | Self::AngularRate | Self::MagneticFlux
        )
    }
}

/// Quality of a reading, ordered from best to worst.
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
pub enum Quality {
    /// A valid value.
    Ok,
    /// A value that may be wrong.
    Suspect,
    /// A value that is too old.
    Stale,
    /// No value; see [`Reading::error`].
    Error,
}

impl Quality {
    /// The worse of two qualities.
    pub fn worst(self, other: Self) -> Self {
        self.max(other)
    }
}

/// The value of a reading of a [`Sensor`](crate::Sensor), which can mix scalars and vectors.
#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Value {
    /// A scalar.
    Scalar(Real),
    /// x, y, z.
    Vector([Real; 3]),
}

impl Value {
    /// The scalar, or NaN for a vector.
    pub fn scalar(self) -> Real {
        match self {
            Value::Scalar(v) => v,
            Value::Vector(_) => Real::NAN,
        }
    }

    /// The vector, or NaNs for a scalar.
    pub fn vector(self) -> [Real; 3] {
        match self {
            Value::Vector(v) => v,
            Value::Scalar(_) => [Real::NAN; 3],
        }
    }
}

/// One measured value. `V` is [`Real`] for scalar sources, `[Real; 3]` for vector sources and
/// [`Value`] for sensors.
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Reading<V = Real> {
    /// In the unit of `quantity`; NaN when `quality` is [`Quality::Error`].
    pub value: V,
    /// What was measured.
    pub quantity: Quantity,
    /// Tells apart several values of one quantity from one device; `""` is the primary one.
    pub channel: &'static str,
    /// Monotonic milliseconds at acquisition. Wraps with period 2^32.
    pub t_ms: u32,
    /// Unix time in seconds, if the platform has a set clock.
    pub t_wall: Option<f64>,
    /// Quality of the value.
    pub quality: Quality,
    /// 1σ, in the unit of `value`.
    pub uncertainty: Option<Real>,
    /// Set when `quality` is [`Quality::Error`].
    pub error: Option<ErrorCode>,
}

impl<V> Reading<V> {
    /// A reading with quality `Ok`.
    pub fn new(value: V, quantity: Quantity, channel: &'static str, t_ms: u32) -> Self {
        Self {
            value,
            quantity,
            channel,
            t_ms,
            t_wall: None,
            quality: Quality::Ok,
            uncertainty: None,
            error: None,
        }
    }

    /// The same reading with another value.
    pub fn map<W>(self, f: impl FnOnce(V) -> W) -> Reading<W> {
        Reading {
            value: f(self.value),
            quantity: self.quantity,
            channel: self.channel,
            t_ms: self.t_ms,
            t_wall: self.t_wall,
            quality: self.quality,
            uncertainty: self.uncertainty,
            error: self.error,
        }
    }
}

impl Reading<Real> {
    /// An `Error` reading with a NaN value.
    pub fn failure(quantity: Quantity, channel: &'static str, t_ms: u32, code: ErrorCode) -> Self {
        Self {
            quality: Quality::Error,
            error: Some(code),
            ..Self::new(Real::NAN, quantity, channel, t_ms)
        }
    }
}

impl Reading<[Real; 3]> {
    /// An `Error` reading with NaN axes.
    pub fn failure(quantity: Quantity, channel: &'static str, t_ms: u32, code: ErrorCode) -> Self {
        Self {
            quality: Quality::Error,
            error: Some(code),
            ..Self::new([Real::NAN; 3], quantity, channel, t_ms)
        }
    }
}

impl Reading<Value> {
    /// An `Error` reading with a NaN value of the shape that `quantity` has.
    pub fn failure(quantity: Quantity, channel: &'static str, t_ms: u32, code: ErrorCode) -> Self {
        let value = if quantity.is_vector() {
            Value::Vector([Real::NAN; 3])
        } else {
            Value::Scalar(Real::NAN)
        };
        Self {
            quality: Quality::Error,
            error: Some(code),
            ..Self::new(value, quantity, channel, t_ms)
        }
    }
}

/// `t` shifted by `ms`, wrapped to 2^32.
pub const fn ticks_add(t: u32, ms: i32) -> u32 {
    t.wrapping_add(ms as u32)
}

/// Signed `a - b`. Valid while the true difference is in `[-2^31, 2^31)` ms.
pub const fn ticks_diff(a: u32, b: u32) -> i32 {
    a.wrapping_sub(b) as i32
}

/// A monotonic millisecond clock. Implemented for closures `Fn() -> u32`.
pub trait Clock {
    /// Current time in ms. Wraps with period 2^32.
    fn now_ms(&self) -> u32;
}

impl<F: Fn() -> u32> Clock for F {
    fn now_ms(&self) -> u32 {
        self()
    }
}

/// A blocking millisecond sleep. Implemented for closures `FnMut(u32)`.
pub trait Sleep {
    /// Block for `ms` milliseconds.
    fn sleep_ms(&mut self, ms: u32);
}

impl<F: FnMut(u32)> Sleep for F {
    fn sleep_ms(&mut self, ms: u32) {
        self(ms)
    }
}

/// Current monotonic time in ms, counted from the first call in this process.
#[cfg(feature = "std")]
pub fn ticks_ms() -> u32 {
    use std::sync::OnceLock;
    static START: OnceLock<std::time::Instant> = OnceLock::new();
    START
        .get_or_init(std::time::Instant::now)
        .elapsed()
        .as_millis() as u32
}

/// [`Clock`] based on [`ticks_ms`].
#[cfg(feature = "std")]
#[derive(Debug, Clone, Copy, Default)]
pub struct StdClock;

#[cfg(feature = "std")]
impl Clock for StdClock {
    fn now_ms(&self) -> u32 {
        ticks_ms()
    }
}

/// [`Sleep`] based on [`std::thread::sleep`].
#[cfg(feature = "std")]
#[derive(Debug, Clone, Copy, Default)]
pub struct StdSleep;

#[cfg(feature = "std")]
impl Sleep for StdSleep {
    fn sleep_ms(&mut self, ms: u32) {
        std::thread::sleep(std::time::Duration::from_millis(ms.into()));
    }
}

/// K to °C, for display.
pub fn celsius(k: Real) -> Real {
    k - 273.15
}
/// °C to K.
pub fn kelvin(c: Real) -> Real {
    c + 273.15
}
/// Ratio to %, for display.
pub fn percent(ratio: Real) -> Real {
    ratio * 100.0
}
/// Pa to hPa, for display.
pub fn hectopascal(pa: Real) -> Real {
    pa / 100.0
}
/// mol/mol to ppm, for display.
pub fn ppm(ratio: Real) -> Real {
    ratio * 1e6
}
/// mol/mol to ppb, for display.
pub fn ppb(ratio: Real) -> Real {
    ratio * 1e9
}
/// kg/m³ to µg/m³, for display.
pub fn ug_per_m3(kg_m3: Real) -> Real {
    kg_m3 * 1e9
}
