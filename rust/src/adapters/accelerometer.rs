//! Sources for the periph accelerometers.

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use embedded_hal::spi::SpiDevice;
use periph::chips::accelerometer::adxl345::Adxl345Minimal;
use periph::chips::accelerometer::adxl362::Adxl362Minimal;
use periph::chips::accelerometer::bma150::Bma150Minimal;
use periph::chips::accelerometer::bma180::Bma180Minimal;
use periph::chips::accelerometer::fxos8700::Fxos8700Minimal;
use periph::chips::accelerometer::lis3dh::Lis3dhMinimal;
use periph::chips::accelerometer::lsm303::Lsm303Minimal;
use periph::chips::accelerometer::mma8451q::Mma8451QMinimal;
use periph::connection::Connection;

use super::{bus, vector, G, UT};
use crate::Quality;

macro_rules! accel {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Acceleration, "")],
            measure: |drv, _state, _| {
                Ok(([vector(drv.read().map_err(bus)?, G)], Quality::Ok))
            }
        }
        new! {
            $marker<I2C: I2c>($drv<I2C>, (), 1) -> I2C::Error;
            (i2c: I2C, addr: u8) { ($drv::new(i2c, addr)?, ()) }
        }
    };
}

accel!(
    /// ADXL345: acceleration.
    Adxl345Source,
    Adxl345,
    Adxl345Minimal
);
accel!(
    /// BMA150: acceleration.
    Bma150Source,
    Bma150,
    Bma150Minimal
);
accel!(
    /// BMA180: acceleration.
    Bma180Source,
    Bma180,
    Bma180Minimal
);
accel!(
    /// MMA8451Q: acceleration.
    Mma8451qSource,
    Mma8451q,
    Mma8451QMinimal
);

source! {
    /// ADXL362 (SPI): acceleration.
    Adxl362Source<SPI: SpiDevice> = Adxl362(Adxl362Minimal<SPI>, ());
    interval_ms: 0,
    quantities: [(Acceleration, "")],
    measure: |drv, _state, _| { Ok(([vector(drv.read().map_err(bus)?, G)], Quality::Ok)) }
}
new! {
    Adxl362<SPI: SpiDevice>(Adxl362Minimal<SPI>, (), 1) -> SPI::Error;
    (spi: SPI) { (Adxl362Minimal::new(spi)?, ()) }
}

source! {
    /// LIS3DH: acceleration.
    Lis3dhSource<I2C: I2c, D: DelayNs> = Lis3dh(Lis3dhMinimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(Acceleration, "")],
    measure: |drv, _state, _| { Ok(([vector(drv.read().map_err(bus)?, G)], Quality::Ok)) }
}
new! {
    Lis3dh<I2C: I2c, D: DelayNs>(Lis3dhMinimal<I2C, D>, (), 1) -> I2C::Error;
    (i2c: I2C, addr: u8, delay: D) { (Lis3dhMinimal::new(Connection::new(i2c), addr, delay)?, ()) }
}

source! {
    /// FXOS8700: acceleration, magnetic flux density.
    Fxos8700Source<I2C: I2c, D: DelayNs> = Fxos8700(Fxos8700Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(Acceleration, ""), (MagneticFlux, "")],
    measure: |drv, _state, _| {
        let a = vector(drv.read_accel().map_err(bus)?, G);
        let m = vector(drv.read_mag().map_err(bus)?, UT);
        Ok(([a, m], Quality::Ok))
    }
}
new! {
    Fxos8700<I2C: I2c, D: DelayNs>(Fxos8700Minimal<I2C, D>, (), 2) -> I2C::Error;
    (i2c: I2C, addr: u8, delay: D) {
        (Fxos8700Minimal::new(Connection::new(i2c), addr, delay)?, ())
    }
}

source! {
    /// LSM303: acceleration, magnetic flux density.
    Lsm303Source<I2C: I2c> = Lsm303(Lsm303Minimal<I2C>, ());
    interval_ms: 0,
    quantities: [(Acceleration, ""), (MagneticFlux, "")],
    measure: |drv, _state, _| {
        let a = vector(drv.read_acceleration().map_err(bus)?, G);
        let m = vector(drv.read_magnetic().map_err(bus)?, UT);
        Ok(([a, m], Quality::Ok))
    }
}
new! {
    Lsm303<I2C: I2c>(Lsm303Minimal<I2C>, (), 2) -> I2C::Error;
    (i2c: I2C) { (Lsm303Minimal::new(i2c)?, ()) }
}
