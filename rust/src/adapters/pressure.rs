//! Sources for the periph pressure chips.

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::pressure::lps22hb::Lps22hbError;
use periph::chips::pressure::*;

use super::{bus, celsius, hpa, si};
use crate::{ErrorCode, Quality};

/// Drivers with `pressure()` and `temperature()`.
macro_rules! plain {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident, $conv:ident, $err:ty) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Pressure, ""), (Temperature, "")],
            measure: |drv, _state, _| {
                let p = drv.pressure().map_err(bus)?;
                let t = drv.temperature().map_err(bus)?;
                Ok(([$conv(p), celsius(t)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c>($drv<I2C>, (), 2) -> $err;
            (i2c: I2C, addr: u8) { ($drv::new(i2c, addr)?, ()) }
        }
    };
}

plain!(
    /// BMP085: pressure, temperature.
    Bmp085Source,
    Bmp085,
    Bmp085Minimal,
    si,
    I2C::Error
);
plain!(
    /// BMP180: pressure, temperature.
    Bmp180Source,
    Bmp180,
    Bmp180Minimal,
    si,
    I2C::Error
);
plain!(
    /// BMP280: pressure, temperature.
    Bmp280Source,
    Bmp280,
    Bmp280Minimal,
    hpa,
    I2C::Error
);
plain!(
    /// BMP384: pressure, temperature.
    Bmp384Source,
    Bmp384,
    Bmp384Minimal,
    hpa,
    I2C::Error
);
plain!(
    /// BMP581: pressure, temperature.
    Bmp581Source,
    Bmp581,
    Bmp581Minimal,
    si,
    I2C::Error
);
plain!(
    /// LPS22DF: pressure, temperature. The driver polls for data without a timeout.
    Lps22dfSource,
    Lps22df,
    Lps22dfMinimal,
    si,
    I2C::Error
);
plain!(
    /// LPS22HB: pressure, temperature.
    Lps22hbSource,
    Lps22hb,
    Lps22hbMinimal,
    si,
    Lps22hbError<I2C::Error>
);

/// LPS33HW: pressure, temperature. periph's driver is the LPS22HB driver.
pub type Lps33hwSource<I2C, C> = Lps22hbSource<I2C, C>;

source! {
    /// LPS28DFW: pressure, temperature.
    Lps28dfwSource<I2C: I2c> = Lps28dfw(Lps28dfwMinimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Pressure, ""), (Temperature, "")],
    measure: |drv, _state, _| {
        let p = drv.read_pressure().map_err(bus)?;
        let t = drv.read_temperature().map_err(bus)?;
        Ok(([hpa(p), celsius(t)], Quality::Ok))
    }
}
new! {
    Lps28dfw<I2C: I2c>(Lps28dfwMinimal<I2C>, (), 2) -> I2C::Error;
    (i2c: I2C, addr: u8) { (Lps28dfwMinimal::new(i2c, addr)?, ()) }
}

source! {
    /// MPL115A2: pressure, temperature (approximate).
    Mpl115a2Source<I2C: I2c, D: DelayNs> = Mpl115a2(Mpl115a2Minimal<I2C>, D);
    interval_ms: 0,
    quantities: [(Pressure, ""), (Temperature, "")],
    measure: |drv, delay, _| {
        let p = drv.read_pressure(delay).map_err(bus)?;
        let t = drv.read_temperature(delay).map_err(bus)?;
        Ok(([si(p), celsius(t)], Quality::Ok))
    }
}
new! {
    Mpl115a2<I2C: I2c, D: DelayNs>(Mpl115a2Minimal<I2C>, D, 2) -> I2C::Error;
    (i2c: I2C, addr: u8, delay: D) { (Mpl115a2Minimal::new(i2c, addr)?, delay) }
}

type Mpl3115a2Error<E> = periph::chips::pressure::mpl3115a2::Error<E>;

fn mpl3115a2_code<E>(e: Mpl3115a2Error<E>) -> ErrorCode {
    match e {
        Mpl3115a2Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    }
}

source! {
    /// MPL3115A2: pressure, temperature.
    Mpl3115a2Source<I2C: I2c, D: DelayNs> = Mpl3115a2(MPL3115A2Minimal<I2C>, D);
    interval_ms: 0,
    quantities: [(Pressure, ""), (Temperature, "")],
    measure: |drv, delay, _| {
        let p = drv.read_pressure(delay).map_err(mpl3115a2_code)?;
        let t = drv.read_temperature(delay).map_err(mpl3115a2_code)?;
        Ok(([si(p), celsius(t)], Quality::Ok))
    }
}
new! {
    Mpl3115a2<I2C: I2c, D: DelayNs>(MPL3115A2Minimal<I2C>, D, 2) -> Mpl3115a2Error<I2C::Error>;
    (i2c: I2C, addr: u8, delay: D) {
        let mut drv = MPL3115A2Minimal::new(i2c, addr);
        drv.init(&mut delay)?;
        (drv, delay)
    }
}

macro_rules! ms56xx {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident, $err:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C>, D);
            interval_ms: 0,
            quantities: [(Pressure, ""), (Temperature, "")],
            measure: |drv, delay, _| {
                let (t, p) = drv.read(delay).map_err(|e| match e {
                    $err::NotReady => ErrorCode::NotReady,
                    _ => ErrorCode::Bus,
                })?;
                Ok(([si(p), celsius(t)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C>, D, 2) -> $err<I2C::Error>;
            (i2c: I2C, addr: u8, delay: D) {
                let mut drv = $drv::new(i2c, addr);
                drv.init(&mut delay)?;
                (drv, delay)
            }
        }
    };
}

ms56xx!(
    /// MS5607: pressure, temperature.
    Ms5607Source,
    Ms5607,
    MS5607Minimal,
    MS5607Error
);
ms56xx!(
    /// MS5611: pressure, temperature.
    Ms5611Source,
    Ms5611,
    MS5611Minimal,
    MS5611Error
);

source! {
    /// SPL06: pressure, temperature.
    Spl06Source<I2C: I2c, D: DelayNs> = Spl06(Spl06Minimal<I2C>, D);
    interval_ms: 0,
    quantities: [(Pressure, ""), (Temperature, "")],
    measure: |drv, delay, _| {
        let m = drv.read(delay).map_err(|e| match e {
            Spl06Error::Timeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([si(m.pressure_pa), celsius(m.temperature_c)], Quality::Ok))
    }
}
new! {
    Spl06<I2C: I2c, D: DelayNs>(Spl06Minimal<I2C>, D, 2) -> Spl06Error<I2C::Error>;
    (i2c: I2C, addr: u8, delay: D) {
        let mut drv = Spl06Minimal::new(i2c, addr);
        drv.init(&mut delay)?;
        (drv, delay)
    }
}
