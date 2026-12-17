//! Sources for the periph gyroscopes.

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::gyroscope::fxas21002c::FXAS21002CMinimal;
use periph::chips::gyroscope::itg3200::Itg3200Minimal;
use periph::chips::gyroscope::l3g4200d::L3g4200dMinimal;
use periph::chips::gyroscope::l3gd20h::L3gd20hMinimal;
use periph::connection::Connection;

use super::{bus, vector, DPS};
use crate::Quality;

source! {
    /// FXAS21002C: angular rate.
    Fxas21002cSource<I2C: I2c, D: DelayNs> = Fxas21002c(FXAS21002CMinimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(AngularRate, "")],
    measure: |drv, _state, _| { Ok(([vector(drv.gyro().map_err(bus)?, 1.0)], Quality::Ok)) }
}
new! {
    Fxas21002c<I2C: I2c, D: DelayNs>(FXAS21002CMinimal<I2C, D>, (), 1) -> I2C::Error;
    (i2c: I2C, addr: u8, delay: D) {
        (FXAS21002CMinimal::new(Connection::new(i2c), addr, delay)?, ())
    }
}

source! {
    /// L3GD20H: angular rate.
    L3gd20hSource<I2C: I2c> = L3gd20h(L3gd20hMinimal<I2C>, ());
    interval_ms: 0,
    quantities: [(AngularRate, "")],
    measure: |drv, _state, _| { Ok(([vector(drv.gyro().map_err(bus)?, 1.0)], Quality::Ok)) }
}
new! {
    L3gd20h<I2C: I2c>(L3gd20hMinimal<I2C>, (), 1) -> I2C::Error;
    (i2c: I2C, addr: u8) { (L3gd20hMinimal::new(i2c, addr)?, ()) }
}

source! {
    /// L3G4200D: angular rate.
    L3g4200dSource<I2C: I2c> = L3g4200d(L3g4200dMinimal<I2C>, ());
    interval_ms: 0,
    quantities: [(AngularRate, "")],
    measure: |drv, _state, _| { Ok(([vector(drv.angular_rate().map_err(bus)?, 1.0)], Quality::Ok)) }
}
new! {
    L3g4200d<I2C: I2c>(L3g4200dMinimal<I2C>, (), 1) -> I2C::Error;
    (i2c: I2C, addr: u8) { (L3g4200dMinimal::new(i2c, addr)?, ()) }
}

source! {
    /// ITG3200: angular rate.
    Itg3200Source<I2C: I2c, D: DelayNs> = Itg3200(Itg3200Minimal<I2C, D>, ());
    interval_ms: 0,
    quantities: [(AngularRate, "")],
    measure: |drv, _state, _| { Ok(([vector(drv.read_gyro().map_err(bus)?, DPS)], Quality::Ok)) }
}
new! {
    Itg3200<I2C: I2c, D: DelayNs>(Itg3200Minimal<I2C, D>, (), 1) -> I2C::Error;
    (i2c: I2C, addr: u8, delay: D) { (Itg3200Minimal::new(i2c, addr, delay)?, ()) }
}
