//! Sources for the periph environmental chips.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::environmental::*;

use super::{bus, celsius, hpa, percent};
use crate::{ErrorCode, Quality};

macro_rules! aht {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident, |$e:ident| $map:expr, $err:ty) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C>, D);
            interval_ms: 1000,
            quantities: [(Temperature, ""), (HumidityRel, "")],
            measure: |drv, delay, _| {
                let (t, rh) = drv.read(delay).map_err(|$e| $map)?;
                Ok(([celsius(t), percent(rh)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C>, D, 2) -> $err;
            (i2c: I2C, addr: u8, delay: D) { ($drv::new(i2c, addr, &mut delay)?, delay) }
        }
    };
}

aht!(
    /// AHT10: temperature, relative humidity.
    Aht10Source,
    Aht10,
    Aht10Minimal,
    |e| match e {
        Aht10Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    Aht10Error<I2C::Error>
);
aht!(
    /// AHT20: temperature, relative humidity.
    Aht20Source,
    Aht20,
    Aht20Minimal,
    |e| match e {
        Aht20Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    Aht20Error<I2C::Error>
);
aht!(
    /// AHT21: temperature, relative humidity.
    Aht21Source,
    Aht21,
    Aht21Minimal,
    |e| bus(e),
    I2C::Error
);

macro_rules! am23xx {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C>, D);
            interval_ms: 2000,
            quantities: [(Temperature, ""), (HumidityRel, "")],
            measure: |drv, delay, _| {
                let (t, rh) = drv.read(delay).map_err(bus)?;
                Ok(([celsius(t), percent(rh)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C>, D, 2) -> Infallible;
            (i2c: I2C, addr: u8, delay: D) { ($drv::new(i2c, addr), delay) }
        }
    };
}

am23xx!(
    /// AM2315: temperature, relative humidity.
    Am2315Source,
    Am2315,
    AM2315Minimal
);
am23xx!(
    /// AM2320: temperature, relative humidity.
    Am2320Source,
    Am2320,
    AM2320Minimal
);

macro_rules! bme {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Temperature, ""), (HumidityRel, ""), (Pressure, "")],
            measure: |drv, _state, _| {
                let t = drv.temperature().map_err(bus)?;
                let rh = drv.humidity().map_err(bus)?;
                let p = drv.pressure().map_err(bus)?;
                Ok(([celsius(t), percent(rh), hpa(p)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c>($drv<I2C>, (), 3) -> I2C::Error;
            (i2c: I2C, addr: u8) { ($drv::new(i2c, addr)?, ()) }
        }
    };
}

bme!(
    /// BME280: temperature, relative humidity, pressure.
    Bme280Source,
    Bme280,
    Bme280Minimal
);
bme!(
    /// BME680: temperature, relative humidity, pressure.
    Bme680Source,
    Bme680,
    Bme680Minimal
);
bme!(
    /// BME688: temperature, relative humidity, pressure.
    Bme688Source,
    Bme688,
    Bme688Minimal
);
