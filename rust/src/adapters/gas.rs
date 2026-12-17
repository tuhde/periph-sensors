//! Sources for the periph gas chips. SGP40 reports a unitless index and is not adapted.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::gas::ccs811::{self, Ccs811Minimal};
use periph::chips::gas::ens160::Ens160Minimal;
use periph::chips::gas::rrh46410::{self, Rrh46410Minimal};
use periph::chips::gas::rrh62000::{self, Rrh62000Minimal};
use periph::chips::gas::scd30::{self, Scd30Minimal};
use periph::chips::gas::scd40::{self, Scd40Minimal};
use periph::chips::gas::scd41::{self, Scd41Minimal};
use periph::chips::gas::sgp30::{self, Sgp30Minimal};
use periph::chips::gas::sps30::{self, Sps30Minimal};

use super::{bus, celsius, percent, ppb, ppm, scaled, ug_m3};
use crate::{ticks_diff, ErrorCode, Quality};

source! {
    /// CCS811: equivalent CO2, TVOC.
    Ccs811Source<I2C: I2c, D: DelayNs> = Ccs811(Ccs811Minimal<I2C>, D);
    interval_ms: 1000,
    quantities: [(Co2, "equivalent"), (Tvoc, "")],
    measure: |drv, delay, _| {
        let m = drv.read(delay).map_err(|e| match e {
            ccs811::Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([ppm(m.eco2_ppm.into()), ppb(m.tvoc_ppb.into())], Quality::Ok))
    }
}
new! {
    Ccs811<I2C: I2c, D: DelayNs>(Ccs811Minimal<I2C>, D, 2) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Ccs811Minimal::new(i2c, addr), delay) }
}

source! {
    /// ENS160: equivalent CO2, TVOC.
    ///
    /// While the chip reports warm-up, initial start-up or no valid output the readings are
    /// `NotReady`: periph's `read_air_quality()` panics in those states, so there is no value
    /// to mark `Suspect` and the source does not call it.
    Ens160Source<I2C: I2c> = Ens160(Ens160Minimal<I2C>, ());
    interval_ms: 1000,
    quantities: [(Co2, "equivalent"), (Tvoc, "")],
    measure: |drv, _state, _| {
        // read_air_quality() also panics when no data arrives, so wait for it here first.
        let status = drv.wait_for_new_data(5000).map_err(bus)?;
        if status & 0x02 == 0 {
            return Err(ErrorCode::Timeout);
        }
        if (status >> 2) & 0x03 != 0 {
            return Err(ErrorCode::NotReady);
        }
        let (_aqi, tvoc_ppb, eco2_ppm) = drv.read_air_quality().map_err(bus)?;
        Ok(([ppm(eco2_ppm), ppb(tvoc_ppb)], Quality::Ok))
    }
}
new! {
    Ens160<I2C: I2c>(Ens160Minimal<I2C>, (), 2) -> I2C::Error;
    (i2c: I2C, addr: u8) { (Ens160Minimal::new(i2c, addr)?, ()) }
}

/// State of an [`Sgp30Source`]: the warm-up.
#[derive(Default)]
pub struct Sgp30Warmup {
    start: u32,
    warm: bool,
}

#[doc(hidden)]
pub struct Sgp30;

/// SGP30: equivalent CO2, TVOC. `Suspect` for the first 15 s after the source is created.
///
/// The chip's baseline algorithm requires a `read()` every 1 s.
pub type Sgp30Source<I2C, D, C> = super::ChipSource<Sgp30, Sgp30Minimal<I2C, D>, Sgp30Warmup, C, 2>;

impl<I2C: I2c, D: DelayNs> super::Chip<Sgp30Minimal<I2C, D>, Sgp30Warmup, 2> for Sgp30 {
    const QUANTITIES: [(crate::Quantity, &'static str); 2] = [
        (crate::Quantity::Co2, "equivalent"),
        (crate::Quantity::Tvoc, ""),
    ];
    const MIN_INTERVAL_MS: u32 = 1000;

    fn start(state: &mut Sgp30Warmup, now_ms: u32) {
        state.start = now_ms;
    }

    fn measure(
        drv: &mut Sgp30Minimal<I2C, D>,
        state: &mut Sgp30Warmup,
        now_ms: u32,
    ) -> super::Measured<2> {
        let m = drv.read().map_err(|e| match e {
            sgp30::Error::Bus(_) | sgp30::Error::Crc | sgp30::Error::InvalidArgument => {
                ErrorCode::Bus
            }
        })?;
        // Latched: the age is not evaluated again, so a wrapping clock cannot undo it.
        state.warm = state.warm || ticks_diff(now_ms, state.start) >= 15_000;
        let quality = if state.warm {
            Quality::Ok
        } else {
            Quality::Suspect
        };
        Ok(([ppm(m.co2eq_ppm.into()), ppb(m.tvoc_ppb.into())], quality))
    }
}
new! {
    Sgp30<I2C: I2c, D: DelayNs>(Sgp30Minimal<I2C, D>, Sgp30Warmup, 2) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Sgp30Minimal::new(i2c, delay, addr), Sgp30Warmup::default()) }
}

source! {
    /// RRH46410: equivalent CO2, TVOC mass. `Suspect` until the driver reports `warmed_up`.
    Rrh46410Source<I2C: I2c, D: DelayNs> = Rrh46410(Rrh46410Minimal<I2C>, D);
    interval_ms: 3000,
    quantities: [(Co2, "equivalent"), (TvocMass, "")],
    measure: |drv, delay, _| {
        let m = drv.read(delay).map_err(|e| match e {
            rrh46410::Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        let quality = if m.warmed_up { Quality::Ok } else { Quality::Suspect };
        Ok(([ppm(m.eco2_ppm.into()), scaled(m.tvoc_mg_m3, 1e-6)], quality))
    }
}
new! {
    Rrh46410<I2C: I2c, D: DelayNs>(Rrh46410Minimal<I2C>, D, 2) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Rrh46410Minimal::new(i2c, addr), delay) }
}

source! {
    /// RRH62000: PM1, PM2.5, PM10, TVOC mass, equivalent CO2, temperature, humidity.
    Rrh62000Source<I2C: I2c, D: DelayNs> = Rrh62000(Rrh62000Minimal<I2C, D>, ());
    interval_ms: 1000,
    quantities: [
        (PmMass, "pm1"), (PmMass, "pm2_5"), (PmMass, "pm10"), (TvocMass, ""),
        (Co2, "equivalent"), (Temperature, ""), (HumidityRel, ""),
    ],
    measure: |drv, _state, _| {
        let m = drv.read().map_err(|e| match e {
            rrh62000::Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok((
            [
                ug_m3(m.pm1_ug_m3), ug_m3(m.pm2_5_ug_m3), ug_m3(m.pm10_ug_m3), ug_m3(m.tvoc as f32),
                ppm(m.eco2_ppm.into()), celsius(m.temperature_c), percent(m.humidity_rh),
            ],
            Quality::Ok,
        ))
    }
}
new! {
    Rrh62000<I2C: I2c, D: DelayNs>(Rrh62000Minimal<I2C, D>, (), 7) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Rrh62000Minimal::new(i2c, delay, addr), ()) }
}

macro_rules! scd {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident, $module:ident, $interval:literal) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C, D>, ());
            interval_ms: $interval,
            quantities: [(Co2, ""), (Temperature, ""), (HumidityRel, "")],
            measure: |drv, _state, _| {
                let m = drv.read().map_err(|e| match e {
                    $module::Error::Timeout => ErrorCode::Timeout,
                    _ => ErrorCode::Bus,
                })?;
                Ok(([ppm(m.co2_ppm), celsius(m.temperature_c), percent(m.humidity_rh)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C, D>, (), 3) -> Infallible;
            (i2c: I2C, addr: u8, delay: D) { ($drv::new(i2c, delay, addr), ()) }
        }
    };
}

scd!(
    /// SCD30: CO2, temperature, relative humidity.
    Scd30Source,
    Scd30,
    Scd30Minimal,
    scd30,
    2000
);
scd!(
    /// SCD40: CO2, temperature, relative humidity.
    Scd40Source,
    Scd40,
    Scd40Minimal,
    scd40,
    5000
);
scd!(
    /// SCD41: CO2, temperature, relative humidity.
    Scd41Source,
    Scd41,
    Scd41Minimal,
    scd41,
    5000
);

source! {
    /// SPS30: PM1, PM2.5, PM4, PM10.
    Sps30Source<I2C: I2c, D: DelayNs> = Sps30(Sps30Minimal<I2C, D>, ());
    interval_ms: 1000,
    quantities: [(PmMass, "pm1"), (PmMass, "pm2_5"), (PmMass, "pm4"), (PmMass, "pm10")],
    measure: |drv, _state, _| {
        let m = drv.read().map_err(|e| match e {
            sps30::Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([ug_m3(m.pm1_0), ug_m3(m.pm2_5), ug_m3(m.pm4_0), ug_m3(m.pm10)], Quality::Ok))
    }
}
new! {
    Sps30<I2C: I2c, D: DelayNs>(Sps30Minimal<I2C, D>, (), 4) -> Infallible;
    (i2c: I2C, addr: u8, delay: D) { (Sps30Minimal::new(i2c, delay, addr), ()) }
}
