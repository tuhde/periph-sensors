//! Sources for the periph light chips.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::light::apds_9930::Apds9930Minimal;
use periph::chips::light::bh1750::BH1750Minimal;
use periph::chips::light::max44009::MAX44009Minimal;
use periph::chips::light::tsl2561::{Tsl2561Error, Tsl2561Minimal};
use periph::chips::light::tsl2591::{Tsl2591Error, Tsl2591Minimal};
use periph::chips::light::vcnl4040::Vcnl4040Minimal;
use periph::chips::light::vcnl4200::Vcnl4200Minimal;
use periph::chips::light::veml6070::VEML6070Full;
use periph::chips::light::veml6075::Veml6075Full;
use periph::chips::light::veml7700::Veml7700Minimal;

use super::{bus, si};
use crate::{ErrorCode, Quality};

source! {
    /// APDS-9930: illuminance.
    Apds9930Source<I2C: I2c> = Apds9930(Apds9930Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Illuminance, "")],
    measure: |drv, _state, _| { Ok(([si(drv.lux().map_err(bus)?)], Quality::Ok)) }
}
impl<I2C: I2c, C: crate::Clock> super::ChipSource<Apds9930, Apds9930Minimal<I2C>, (), C, 1> {
    /// Construct the periph driver and the source on top of it. The delay is only needed
    /// during construction.
    pub fn new(i2c: I2C, addr: u8, delay: &mut impl DelayNs, clock: C) -> Result<Self, I2C::Error> {
        Ok(Self::from_driver(
            Apds9930Minimal::new(i2c, addr, delay)?,
            clock,
        ))
    }
}

source! {
    /// MAX44009: illuminance.
    Max44009Source<I2C: I2c> = Max44009(MAX44009Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Illuminance, "")],
    measure: |drv, _state, _| { Ok(([si(drv.lux().map_err(bus)?)], Quality::Ok)) }
}
new! {
    Max44009<I2C: I2c>(MAX44009Minimal<I2C>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8) { (MAX44009Minimal::new(i2c, addr), ()) }
}

source! {
    /// BH1750: illuminance.
    Bh1750Source<I2C: I2c, D: DelayNs> = Bh1750(BH1750Minimal<I2C>, D);
    interval_ms: 0,
    quantities: [(Illuminance, "")],
    measure: |drv, delay, _| { Ok(([si(drv.read(delay).map_err(bus)?)], Quality::Ok)) }
}
new! {
    Bh1750<I2C: I2c, D: DelayNs>(BH1750Minimal<I2C>, D, 1) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (BH1750Minimal::new(i2c, addr), delay) }
}

source! {
    /// TSL2591: illuminance. Saturation gives `Error` / `Range`.
    Tsl2591Source<I2C: I2c, D: DelayNs> = Tsl2591(Tsl2591Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(Illuminance, "")],
    measure: |drv, _state, _| {
        let lux = drv.read().map_err(|e| match e {
            Tsl2591Error::Saturated { .. } => ErrorCode::Range,
            Tsl2591Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([si(lux)], Quality::Ok))
    }
}
new! {
    Tsl2591<I2C: I2c, D: DelayNs>(Tsl2591Minimal<I2C, D>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Tsl2591Minimal::new(i2c, delay, addr), ()) }
}

source! {
    /// TSL2561: illuminance. Saturation gives `Error` / `Range`.
    Tsl2561Source<I2C: I2c> = Tsl2561(Tsl2561Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Illuminance, "")],
    measure: |drv, _state, _| {
        let lux = drv.read_lux().map_err(|e| match e {
            Tsl2561Error::Saturated { .. } => ErrorCode::Range,
            _ => ErrorCode::Bus,
        })?;
        Ok(([si(lux)], Quality::Ok))
    }
}
new! {
    Tsl2561<I2C: I2c>(Tsl2561Minimal<I2C>, (), 1) -> Infallible;
    (i2c: I2C, addr: u8) { (Tsl2561Minimal::new(i2c, addr), ()) }
}

/// Drivers that own their delay and have `read_lux()`.
macro_rules! lux {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C, D>, ());
            interval_ms: 0,
            quantities: [(Illuminance, "")],
            measure: |drv, _state, _| { Ok(([si(drv.read_lux().map_err(bus)?)], Quality::Ok)) }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C, D>, (), 1) -> Infallible;
            (i2c: I2C, addr: u8, delay: D) { ($drv::new(i2c, delay, addr), ()) }
        }
    };
}

lux!(
    /// VEML7700: illuminance.
    Veml7700Source,
    Veml7700,
    Veml7700Minimal
);
lux!(
    /// VCNL4040: illuminance.
    Vcnl4040Source,
    Vcnl4040,
    Vcnl4040Minimal
);
lux!(
    /// VCNL4200: illuminance.
    Vcnl4200Source,
    Vcnl4200,
    Vcnl4200Minimal
);

source! {
    /// VEML6070: UVA irradiance on channel `"uva"`. Uses the Full driver.
    Veml6070Source<I2C: I2c> = Veml6070(VEML6070Full<I2C>, f32);
    interval_ms: 0,
    quantities: [(Irradiance, "uva")],
    measure: |drv, rset_kohm, _| {
        Ok(([si(drv.read_irradiance(*rset_kohm).map_err(bus)?)], Quality::Ok))
    }
}
new! {
    Veml6070<I2C: I2c>(VEML6070Full<I2C>, f32, 1) -> Infallible;
    (i2c: I2C, rset_kohm: f32) { (VEML6070Full::new(i2c), rset_kohm) }
}

source! {
    /// VEML6075: irradiance on channels `"uva"` and `"uvb"`. Uses the Full driver.
    Veml6075Source<I2C: I2c, D: DelayNs> = Veml6075(Veml6075Full<I2C, D>, ());
    interval_ms: 0,
    quantities: [(Irradiance, "uva"), (Irradiance, "uvb")],
    measure: |drv, _state, _| {
        let a = drv.read_uva_irradiance().map_err(bus)?;
        let b = drv.read_uvb_irradiance().map_err(bus)?;
        Ok(([si(a), si(b)], Quality::Ok))
    }
}
new! {
    Veml6075<I2C: I2c, D: DelayNs>(Veml6075Full<I2C, D>, (), 2) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Veml6075Full::new(i2c, delay, addr), ()) }
}
