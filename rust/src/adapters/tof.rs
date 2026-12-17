//! Sources for the periph time-of-flight chips.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::tof::vl53l0x::{Vl53l0xError, Vl53l0xMinimal};
use periph::chips::tof::vl53l1x::{Vl53l1xError, Vl53l1xMinimal};
use periph::chips::tof::vl6180x::{Vl6180xError, Vl6180xMinimal};

use super::scaled;
use crate::{ErrorCode, Quality};

macro_rules! vl53 {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident, $err:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C, D>, ());
            interval_ms: 0,
            quantities: [(Distance, "")],
            measure: |drv, _state, _| {
                let mm = drv.distance().map_err(|e| match e {
                    $err::Timeout => ErrorCode::Timeout,
                    _ => ErrorCode::Bus,
                })?;
                if !drv.range_valid() {
                    return Err(ErrorCode::Range);
                }
                Ok(([scaled(mm.into(), 0.001)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C, D>, (), 1) -> $err<I2C::Error>;
            (i2c: I2C, addr: u8, delay: D) { ($drv::new(i2c, addr, delay)?, ()) }
        }
    };
}

vl53!(
    /// VL53L0X: distance. An invalid range status gives `Error` / `Range`.
    Vl53l0xSource,
    Vl53l0x,
    Vl53l0xMinimal,
    Vl53l0xError
);
vl53!(
    /// VL53L1X: distance. An invalid range status gives `Error` / `Range`.
    Vl53l1xSource,
    Vl53l1x,
    Vl53l1xMinimal,
    Vl53l1xError
);

source! {
    /// VL6180X: distance. A range error code gives `Error` / `Range`.
    Vl6180xSource<I2C: I2c, D: DelayNs> = Vl6180x(Vl6180xMinimal<I2C>, D);
    interval_ms: 0,
    quantities: [(Distance, "")],
    measure: |drv, delay, _| {
        let mm = drv.read_range(delay).map_err(|e| match e {
            Vl6180xError::Range(_) => ErrorCode::Range,
            Vl6180xError::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([scaled(mm.into(), 0.001)], Quality::Ok))
    }
}
new! {
    Vl6180x<I2C: I2c, D: DelayNs>(Vl6180xMinimal<I2C>, D, 1) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Vl6180xMinimal::new(i2c, addr), delay) }
}
