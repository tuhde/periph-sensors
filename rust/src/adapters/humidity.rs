//! Sources for the periph humidity chips.

use core::convert::Infallible;

use embedded_hal::delay::DelayNs;
use embedded_hal::digital::InputPin;
use embedded_hal::i2c::I2c;
use periph::chips::humidity::*;

use super::{celsius, percent};
use crate::{ErrorCode, Quality};

macro_rules! humidity {
    (
        $(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident,
        |$e:ident| $map:expr, $err:ty,
        |$i2c:ident, $addr:ident, $delay:ident| $construct:block
    ) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c, D: DelayNs> = $marker($drv<I2C>, D);
            interval_ms: 0,
            quantities: [(Temperature, ""), (HumidityRel, "")],
            measure: |drv, delay, _| {
                let (t, rh) = drv.read(delay).map_err(|$e| $map)?;
                Ok(([celsius(t), percent(rh)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c, D: DelayNs>($drv<I2C>, D, 2) -> $err;
            ($i2c: I2C, $addr: u8, $delay: D) { ($construct, $delay) }
        }
    };
}

humidity!(
    /// HDC1008: temperature, relative humidity.
    Hdc1008Source,
    Hdc1008,
    HDC1008Minimal,
    |e| match e {
        HDC1008Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    HDC1008Error<I2C::Error>,
    |i2c, addr, delay| {
        let mut drv = HDC1008Minimal::new(i2c, addr);
        drv.init()?;
        drv
    }
);
humidity!(
    /// HDC1080: temperature, relative humidity.
    Hdc1080Source,
    Hdc1080,
    HDC1080Minimal,
    |e| match e {
        HDC1080Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    HDC1080Error<I2C::Error>,
    |i2c, addr, delay| {
        let mut drv = HDC1080Minimal::new(i2c, addr);
        drv.init()?;
        drv
    }
);
humidity!(
    /// HS3001, HS3002, HS3003: temperature, relative humidity.
    Hs30xxSource,
    Hs30xx,
    HS30xxMinimal,
    |e| match e {
        HS30xxError::Stale => ErrorCode::NotReady,
        _ => ErrorCode::Bus,
    },
    Infallible,
    |i2c, addr, delay| { HS30xxMinimal::new(i2c, addr) }
);
humidity!(
    /// HS4001, HS4003: temperature, relative humidity.
    Hs40xxSource,
    Hs40xx,
    HS40xxMinimal,
    |e| super::bus(e),
    Infallible,
    |i2c, addr, delay| { HS40xxMinimal::new(i2c, addr) }
);
humidity!(
    /// HTS221: temperature, relative humidity.
    Hts221Source,
    Hts221,
    HTS221Minimal,
    |e| match e {
        HTS221Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    HTS221Error<I2C::Error>,
    |i2c, addr, delay| {
        let mut drv = HTS221Minimal::new(i2c, addr);
        drv.init()?;
        drv
    }
);
humidity!(
    /// HTU21D(F): temperature, relative humidity.
    Htu21dfSource,
    Htu21df,
    HTU21DFMinimal,
    |e| match e {
        HTU21DFError::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    HTU21DFError<I2C::Error>,
    |i2c, addr, delay| {
        let mut drv = HTU21DFMinimal::new(i2c, addr);
        drv.init(&mut delay)?;
        drv
    }
);
humidity!(
    /// HTU31D: temperature, relative humidity.
    Htu31dSource,
    Htu31d,
    HTU31DMinimal,
    |e| super::bus(e),
    HTU31DError<I2C::Error>,
    |i2c, addr, delay| {
        let mut drv = HTU31DMinimal::new(i2c, addr);
        drv.init(&mut delay)?;
        drv
    }
);
humidity!(
    /// SHT31: temperature, relative humidity.
    Sht31Source,
    Sht31,
    Sht31Minimal,
    |e| match e {
        Sht31Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    Sht31Error<I2C::Error>,
    |i2c, addr, delay| { Sht31Minimal::new(i2c, addr, &mut delay)? }
);
humidity!(
    /// SHTC3: temperature, relative humidity.
    Shtc3Source,
    Shtc3,
    SHTC3Minimal,
    |e| super::bus(e),
    SHTC3Error<I2C::Error>,
    |i2c, addr, delay| {
        let mut drv = SHTC3Minimal::new(i2c, addr);
        drv.init(&mut delay)?;
        drv
    }
);
humidity!(
    /// Si7021: temperature, relative humidity.
    Si7021Source,
    Si7021,
    Si7021Minimal,
    |e| match e {
        Si7021Error::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    Infallible,
    |i2c, addr, delay| { Si7021Minimal::new(i2c, addr) }
);

fn dht_code<PE>(e: Dht11Error<PE>) -> ErrorCode {
    match e {
        Dht11Error::Connection(periph::connection::dhtxx::DHTxxError::Timeout) => {
            ErrorCode::Timeout
        }
        _ => ErrorCode::Bus,
    }
}

source! {
    /// DHT11 on a bare-metal target: temperature, relative humidity. Wrap the driver with
    /// `from_parts(driver, (delay_ms, delay_us), clock)`, where both delays are closures
    /// taking a `u32`.
    Dht11Source<P: InputPin, MS: FnMut(u32), US: FnMut(u32)> = Dht11(Dht11MinimalEsp32s3<P>, (MS, US));
    interval_ms: 2000,
    quantities: [(Temperature, ""), (HumidityRel, "")],
    measure: |drv, delays, _| {
        let (t, rh) = drv.read(&mut delays.0, &mut delays.1).map_err(dht_code)?;
        Ok(([celsius(t), percent(rh)], Quality::Ok))
    }
}

#[cfg(feature = "std")]
source! {
    /// DHT11 on Linux: temperature, relative humidity. Wrap the driver with
    /// `from_driver(driver, clock)`.
    Dht11LinuxSource<P: PinIo> = Dht11Linux(Dht11Minimal<P>, ());
    interval_ms: 2000,
    quantities: [(Temperature, ""), (HumidityRel, "")],
    measure: |drv, _state, _| {
        let (t, rh) = drv.read().map_err(dht_code)?;
        Ok(([celsius(t), percent(rh)], Quality::Ok))
    }
}

/// A pin that can be read and driven, as the Linux DHT11 driver needs it.
#[cfg(feature = "std")]
pub trait PinIo: InputPin + embedded_hal::digital::OutputPin {}
#[cfg(feature = "std")]
impl<P: InputPin + embedded_hal::digital::OutputPin> PinIo for P {}
