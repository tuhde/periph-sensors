//! Sources for the periph magnetometers.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::magnetometer::ak8975::{self, Ak8975Minimal};
use periph::chips::magnetometer::hmc5883l::Hmc5883lMinimal;
use periph::chips::magnetometer::ist8310::{self, Ist8310Minimal};
use periph::chips::magnetometer::mag3110::{self, Mag3110Minimal};

use super::{bus, vector, UT};
use crate::{ErrorCode, Quality, Real, Value};

source! {
    /// AK8975: magnetic flux density. Overflow gives `Error` / `Range`.
    Ak8975Source<I2C: I2c, D: DelayNs> = Ak8975(Ak8975Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(MagneticFlux, "")],
    measure: |drv, _state, _| {
        let field = drv.read_field().map_err(|e| match e {
            ak8975::Error::Timeout => ErrorCode::Timeout,
            ak8975::Error::Overflow => ErrorCode::Range,
            _ => ErrorCode::Bus,
        })?;
        Ok(([vector(field, UT)], Quality::Ok))
    }
}
new! {
    Ak8975<I2C: I2c, D: DelayNs>(Ak8975Minimal<I2C, D>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Ak8975Minimal::new(i2c, delay, addr), ()) }
}

source! {
    /// IST8310: magnetic flux density.
    Ist8310Source<I2C: I2c, D: DelayNs> = Ist8310(Ist8310Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(MagneticFlux, "")],
    measure: |drv, _state, _| {
        let field = drv.read_field().map_err(|e| match e {
            ist8310::Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([vector(field, UT)], Quality::Ok))
    }
}
new! {
    Ist8310<I2C: I2c, D: DelayNs>(Ist8310Minimal<I2C, D>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Ist8310Minimal::new(i2c, delay, addr), ()) }
}

source! {
    /// MAG3110: magnetic flux density.
    Mag3110Source<I2C: I2c, D: DelayNs> = Mag3110(Mag3110Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(MagneticFlux, "")],
    measure: |drv, _state, _| {
        let field = drv.read_field().map_err(|e| match e {
            mag3110::Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([vector(field, UT)], Quality::Ok))
    }
}
new! {
    Mag3110<I2C: I2c, D: DelayNs>(Mag3110Minimal<I2C, D>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Mag3110Minimal::new(i2c, delay, addr), ()) }
}

source! {
    /// HMC5883L: magnetic flux density. An overflowing axis gives `Error` / `Range`.
    Hmc5883lSource<I2C: I2c> = Hmc5883l(Hmc5883lMinimal<I2C>, ());
    interval_ms: 0,
    quantities: [(MagneticFlux, "")],
    measure: |drv, _state, _| {
        let (x, y, z) = drv.magnetic_field().map_err(bus)?;
        let axis = |a: Option<f32>| a.map_or(Real::NAN, Real::from);
        Ok(([Value::Vector([axis(x), axis(y), axis(z)])], Quality::Ok))
    }
}
new! {
    Hmc5883l<I2C: I2c>(Hmc5883lMinimal<I2C>, (), 1) -> I2C::Error;
    (i2c: I2C, addr: u8) { (Hmc5883lMinimal::new(i2c, addr)?, ()) }
}
