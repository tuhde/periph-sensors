//! Sources for the periph temperature chips.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::temperature::lm75b::*;
use periph::chips::temperature::mcp9808::*;
use periph::chips::temperature::mlx90614::*;
use periph::chips::temperature::mlx90632::*;
use periph::chips::temperature::mlx90640::*;
use periph::chips::temperature::stds75::*;
use periph::chips::temperature::tmp007::*;
use periph::chips::temperature::tmp102::*;
use periph::chips::temperature::tmp117::*;

use super::{bus, celsius};
use crate::model::{Clock, Quality, Quantity, Reading, Real, Value};
use crate::source::Sensor;
use crate::source_full::{ImageReading, ImageSource};
use crate::ErrorCode;

/// Drivers with `read_temperature()` as their only measurement.
macro_rules! plain {
    (
        $(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident, $err:ty,
        |$i2c:ident, $addr:ident| $construct:expr
    ) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Temperature, "")],
            measure: |drv, _state, _| {
                Ok(([celsius(drv.read_temperature().map_err(bus)?)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c>($drv<I2C>, (), 1) -> $err;
            ($i2c: I2C, $addr: u8) { ($construct, ()) }
        }
    };
}

plain!(
    /// LM75B: temperature.
    Lm75bSource,
    Lm75b,
    Lm75bMinimal,
    Infallible,
    |i2c, addr| Lm75bMinimal::new(i2c, addr)
);
plain!(
    /// MCP9808: temperature.
    Mcp9808Source,
    Mcp9808,
    Mcp9808Minimal,
    Mcp9808Error<I2C::Error>,
    |i2c, addr| Mcp9808Minimal::new(i2c, addr)?
);
plain!(
    /// STDS75: temperature.
    Stds75Source,
    Stds75,
    Stds75Minimal,
    Infallible,
    |i2c, addr| Stds75Minimal::new(i2c, addr)
);
plain!(
    /// TMP102: temperature.
    Tmp102Source,
    Tmp102,
    Tmp102Minimal,
    Infallible,
    |i2c, addr| Tmp102Minimal::new(i2c, addr)
);
plain!(
    /// TMP117: temperature.
    Tmp117Source,
    Tmp117,
    Tmp117Minimal,
    Tmp117Error<I2C::Error>,
    |i2c, addr| Tmp117Minimal::new(i2c, addr)?
);

source! {
    /// MLX90614: object temperature on channel `"object"`.
    Mlx90614Source<I2C: I2c> = Mlx90614(Mlx90614Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Temperature, "object")],
    measure: |drv, _state, _| {
        Ok(([celsius(drv.read_object_temperature().map_err(bus)?)], Quality::Ok))
    }
}
new! {
    Mlx90614<I2C: I2c>(Mlx90614Minimal<I2C>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8) { (Mlx90614Minimal::new(i2c, addr), ()) }
}

source! {
    /// MLX90632: temperature on channels `"object"` and `"ambient"`.
    Mlx90632Source<I2C: I2c, D: DelayNs> = Mlx90632(Mlx90632Minimal<I2C>, D);
    interval_ms: 0,
    quantities: [(Temperature, "object"), (Temperature, "ambient")],
    measure: |drv, delay, _| {
        let (object, ambient) = drv.read(delay).map_err(|e| match e {
            Mlx90632Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([celsius(object), celsius(ambient)], Quality::Ok))
    }
}
new! {
    Mlx90632<I2C: I2c, D: DelayNs>(Mlx90632Minimal<I2C>, D, 2) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Mlx90632Minimal::new(i2c, addr), delay) }
}

source! {
    /// TMP007: temperature on channels `"object"` and `"die"`.
    Tmp007Source<I2C: I2c, D: DelayNs> = Tmp007(Tmp007Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(Temperature, "object"), (Temperature, "die")],
    measure: |drv, _state, _| {
        let object = match drv.object_temperature() {
            Ok(t) => celsius(t),
            Err(Tmp007Error::DataInvalid) => Value::Scalar(Real::NAN),
            Err(_) => return Err(ErrorCode::Bus),
        };
        let die = drv.die_temperature().map_err(bus)?;
        Ok(([object, celsius(die)], Quality::Ok))
    }
}
new! {
    Tmp007<I2C: I2c, D: DelayNs>(Tmp007Minimal<I2C, D>, (), 2) -> Tmp007Error<I2C::Error>;
    (i2c: I2C, addr: u8, delay: D) { (Tmp007Minimal::new(i2c, addr, delay)?, ()) }
}

/// MLX90640: the ambient temperature as a [`Sensor`] on channel `"ambient"`, and the 32x24
/// thermal image through [`Mlx90640Source::image`].
///
/// The image buffer is part of the source: 768 values, 6 kB with `f64` and 3 kB with `float32`.
/// Reading an image needs another 3 kB of stack.
pub struct Mlx90640Source<I2C, D, C> {
    driver: Mlx90640Minimal<I2C>,
    delay: D,
    clock: C,
    ambient: [Reading<Value>; 1],
    pixels: [Real; MLX90640_PIXELS],
}

fn mlx90640_code<E>(e: Mlx90640Error<E>) -> ErrorCode {
    match e {
        Mlx90640Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    }
}

impl<I2C: I2c, D: DelayNs, C: Clock> Mlx90640Source<I2C, D, C> {
    /// Construct the periph driver and the source on top of it.
    pub fn new(i2c: I2C, addr: u8, delay: D, clock: C) -> Self {
        Self::from_parts(Mlx90640Minimal::new(i2c, addr), delay, clock)
    }

    /// Wrap an existing driver together with the delay provider it is read with.
    pub fn from_parts(driver: Mlx90640Minimal<I2C>, delay: D, clock: C) -> Self {
        Self {
            driver,
            delay,
            clock,
            ambient: [Reading::new(
                Value::Scalar(0.0),
                Quantity::Temperature,
                "ambient",
                0,
            )],
            pixels: [Real::NAN; MLX90640_PIXELS],
        }
    }

    /// The periph driver.
    pub fn driver_mut(&mut self) -> &mut Mlx90640Minimal<I2C> {
        &mut self.driver
    }

    /// The thermal image as an [`ImageSource`], channel `"object"`, in K. Failed pixels are NaN
    /// and do not make the reading an error.
    pub fn image(&mut self) -> Mlx90640Image<'_, I2C, D, C> {
        Mlx90640Image(self)
    }
}

impl<I2C: I2c, D: DelayNs, C: Clock> Sensor for Mlx90640Source<I2C, D, C> {
    fn quantities(&self) -> &[(Quantity, &'static str)] {
        &[(Quantity::Temperature, "ambient")]
    }

    fn read(&mut self) -> &[Reading<Value>] {
        let now = self.clock.now_ms();
        self.ambient[0] = match self.driver.read_ambient(&mut self.delay) {
            Ok(t) if !t.is_nan() => Reading::new(celsius(t), Quantity::Temperature, "ambient", now),
            Ok(_) => {
                Reading::<Value>::failure(Quantity::Temperature, "ambient", now, ErrorCode::Range)
            }
            Err(e) => {
                Reading::<Value>::failure(Quantity::Temperature, "ambient", now, mlx90640_code(e))
            }
        };
        &self.ambient
    }
}

/// The thermal image of an [`Mlx90640Source`].
pub struct Mlx90640Image<'a, I2C, D, C>(&'a mut Mlx90640Source<I2C, D, C>);

impl<I2C: I2c, D: DelayNs, C: Clock> ImageSource for Mlx90640Image<'_, I2C, D, C> {
    fn quantity(&self) -> Quantity {
        Quantity::Temperature
    }
    fn channel(&self) -> &'static str {
        "object"
    }
    fn width(&self) -> usize {
        32
    }
    fn height(&self) -> usize {
        24
    }
    fn read(&mut self) -> ImageReading<'_> {
        let src = &mut *self.0;
        let t_ms = src.clock.now_ms();
        let mut frame = [0.0f32; MLX90640_PIXELS];
        let error = match src.driver.read_frame(&mut src.delay, &mut frame) {
            Ok(()) => {
                for (out, c) in src.pixels.iter_mut().zip(frame) {
                    *out = Real::from(c) + 273.15;
                }
                None
            }
            Err(e) => {
                src.pixels.fill(Real::NAN);
                Some(mlx90640_code(e))
            }
        };
        ImageReading {
            pixels: &src.pixels,
            quantity: Quantity::Temperature,
            channel: "object",
            t_ms,
            quality: if error.is_some() {
                Quality::Error
            } else {
                Quality::Ok
            },
            error,
        }
    }
}
