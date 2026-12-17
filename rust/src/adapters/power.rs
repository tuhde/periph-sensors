//! Sources for the periph power chips.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::power::ade7953::Ade7953Minimal;
use periph::chips::power::axp2101::Axp2101Minimal;
use periph::chips::power::ina219::Ina219Minimal;
use periph::chips::power::ina226::Ina226Minimal;
use periph::chips::power::ina260::Ina260Minimal;
use periph::chips::power::ina3221::Ina3221Minimal;
use periph::chips::power::lc709203f::{Lc709203fError, Lc709203fMinimal};
use periph::chips::power::lm25066::Lm25066Minimal;
use periph::chips::power::ltc4151::Ltc4151Minimal;
use periph::chips::power::max17048::Max17048Minimal;

use super::{bus, celsius, percent, si};
use crate::{Quality, Real, Value};

macro_rules! shunt {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Voltage, ""), (Voltage, "shunt"), (Current, ""), (Power, "")],
            measure: |drv, _state, _| {
                Ok((
                    [
                        si(drv.voltage().map_err(bus)?),
                        si(drv.shunt_voltage().map_err(bus)?),
                        si(drv.current().map_err(bus)?),
                        si(drv.power().map_err(bus)?),
                    ],
                    Quality::Ok,
                ))
            }
        }
        new! {
            $marker<I2C: I2c>($drv<I2C>, (), 4) -> I2C::Error;
            (i2c: I2C, addr: u8, r_shunt: f32, max_current: f32) {
                ($drv::new(i2c, addr, r_shunt, max_current)?, ())
            }
        }
    };
}

shunt!(
    /// INA219: bus voltage, shunt voltage, current, power.
    Ina219Source,
    Ina219,
    Ina219Minimal
);
shunt!(
    /// INA226: bus voltage, shunt voltage, current, power.
    Ina226Source,
    Ina226,
    Ina226Minimal
);

macro_rules! vip {
    (
        $(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident,
        ($($arg:ident: $ty:ty),*)
    ) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Voltage, ""), (Current, ""), (Power, "")],
            measure: |drv, _state, _| {
                Ok((
                    [
                        si(drv.voltage().map_err(bus)?),
                        si(drv.current().map_err(bus)?),
                        si(drv.power().map_err(bus)?),
                    ],
                    Quality::Ok,
                ))
            }
        }
        new! {
            $marker<I2C: I2c>($drv<I2C>, (), 3) -> I2C::Error;
            (i2c: I2C, addr: u8 $(, $arg: $ty)*) { ($drv::new(i2c, addr $(, $arg)*)?, ()) }
        }
    };
}

vip!(
    /// INA260: voltage, current, power.
    Ina260Source,
    Ina260,
    Ina260Minimal,
    ()
);
vip!(
    /// LTC4151: voltage, current, power.
    Ltc4151Source, Ltc4151, Ltc4151Minimal, (r_sense: f32)
);

source! {
    /// INA3221: voltage, current and power on channels `"ch1"`, `"ch2"`, `"ch3"`.
    Ina3221Source<I2C: I2c> = Ina3221(Ina3221Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [
        (Voltage, "ch1"), (Current, "ch1"), (Power, "ch1"),
        (Voltage, "ch2"), (Current, "ch2"), (Power, "ch2"),
        (Voltage, "ch3"), (Current, "ch3"), (Power, "ch3"),
    ],
    measure: |drv, _state, _| {
        let mut out = [Value::Scalar(0.0); 9];
        for (i, three) in out.chunks_exact_mut(3).enumerate() {
            let ch = i as u8 + 1;
            three[0] = si(drv.voltage(ch).map_err(bus)?);
            three[1] = si(drv.current(ch).map_err(bus)?);
            three[2] = si(drv.power(ch).map_err(bus)?);
        }
        Ok((out, Quality::Ok))
    }
}
new! {
    Ina3221<I2C: I2c>(Ina3221Minimal<I2C>, (), 9) -> Infallible;
    (i2c: I2C, addr: u8, r_shunt: f32) { (Ina3221Minimal::new(i2c, addr, r_shunt), ()) }
}

source! {
    /// ADE7953: RMS voltage, RMS current, active power, active energy.
    ///
    /// Energy is the total since the source was created. The driver's `active_energy()` clears
    /// the chip's accumulator, so nothing else should call it.
    Ade7953Source<I2C: I2c> = Ade7953(Ade7953Minimal<I2C>, f64);
    interval_ms: 0,
    quantities: [(Voltage, ""), (Current, ""), (Power, ""), (Energy, "")],
    measure: |drv, total_wh, _| {
        let v = si(drv.voltage().map_err(bus)?);
        let i = si(drv.current().map_err(bus)?);
        let p = si(drv.active_power().map_err(bus)?);
        // Last, so that no later failure can lose what this call cleared from the chip.
        let wh = drv.active_energy().map_err(bus)?;
        let energy = if wh.is_nan() {
            Real::NAN
        } else {
            *total_wh += f64::from(wh);
            (*total_wh * 3600.0) as Real
        };
        Ok(([v, i, p, Value::Scalar(energy)], Quality::Ok))
    }
}
impl<I2C: I2c, C: crate::Clock> super::ChipSource<Ade7953, Ade7953Minimal<I2C>, f64, C, 4> {
    /// Construct the periph driver and the source on top of it. The delay is only needed
    /// during construction.
    pub fn new(
        i2c: I2C,
        addr: u8,
        voltage_gain: f32,
        current_gain: f32,
        delay: &mut impl DelayNs,
        clock: C,
    ) -> Result<Self, I2C::Error> {
        let driver = Ade7953Minimal::new(i2c, addr, voltage_gain, current_gain, delay)?;
        Ok(Self::from_driver(driver, clock))
    }
}

source! {
    /// LM25066: input and output (`"out"`) voltage, current, power, temperature (`"internal"`).
    Lm25066Source<I2C: I2c> = Lm25066(Lm25066Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Voltage, ""), (Voltage, "out"), (Current, ""), (Power, ""), (Temperature, "internal")],
    measure: |drv, _state, _| {
        Ok((
            [
                si(drv.voltage_in().map_err(bus)?),
                si(drv.voltage_out().map_err(bus)?),
                si(drv.current().map_err(bus)?),
                si(drv.power().map_err(bus)?),
                celsius(drv.temperature().map_err(bus)?),
            ],
            Quality::Ok,
        ))
    }
}
new! {
    Lm25066<I2C: I2c>(Lm25066Minimal<I2C>, (), 5) -> Infallible;
    (i2c: I2C, addr: u8, r_sense_mohm: f32, current_limit_high: bool) {
        (Lm25066Minimal::new(i2c, addr, r_sense_mohm, current_limit_high), ())
    }
}

source! {
    /// AXP2101: battery voltage, state of charge.
    Axp2101Source<I2C: I2c> = Axp2101(Axp2101Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Voltage, ""), (ChargeState, "")],
    measure: |drv, _state, _| {
        let v = drv.battery_voltage().map_err(bus)?;
        let soc = drv.battery_percent().map_err(bus)?;
        Ok(([si(v), percent(soc.into())], Quality::Ok))
    }
}
new! {
    Axp2101<I2C: I2c>(Axp2101Minimal<I2C>, (), 2) -> I2C::Error;
    (i2c: I2C, addr: u8) { (Axp2101Minimal::new(i2c, addr)?, ()) }
}

source! {
    /// LC709203F: cell voltage, state of charge, temperature (`"cell"`).
    Lc709203fSource<I2C: I2c> = Lc709203f(Lc709203fMinimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Voltage, ""), (ChargeState, ""), (Temperature, "cell")],
    measure: |drv, _state, _| {
        Ok((
            [
                si(drv.voltage().map_err(bus)?),
                percent(drv.percent().map_err(bus)?),
                celsius(drv.temperature().map_err(bus)?),
            ],
            Quality::Ok,
        ))
    }
}
impl<I2C: I2c, C: crate::Clock> super::ChipSource<Lc709203f, Lc709203fMinimal<I2C>, (), C, 3> {
    /// Construct the periph driver and the source on top of it. The delay is only needed
    /// during construction.
    pub fn new(
        i2c: I2C,
        addr: u8,
        capacity_mah: u32,
        profile: u8,
        delay: &mut impl DelayNs,
        clock: C,
    ) -> Result<Self, Lc709203fError<I2C::Error>> {
        let driver = Lc709203fMinimal::new(i2c, addr, capacity_mah, profile, delay)?;
        Ok(Self::from_driver(driver, clock))
    }
}

source! {
    /// MAX17048: cell voltage, state of charge.
    Max17048Source<I2C: I2c> = Max17048(Max17048Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Voltage, ""), (ChargeState, "")],
    measure: |drv, _state, _| {
        let v = drv.voltage().map_err(bus)?;
        let soc = drv.percent().map_err(bus)?;
        Ok(([si(v), percent(soc)], Quality::Ok))
    }
}
new! {
    Max17048<I2C: I2c>(Max17048Minimal<I2C>, (), 2) -> I2C::Error;
    (i2c: I2C, addr: u8, cells: u8) { (Max17048Minimal::new(i2c, addr, cells)?, ()) }
}
