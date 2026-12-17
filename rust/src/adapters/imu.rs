//! Sources for the periph IMUs.
//!
//! The magnetometers of ICM20948, MPU9250 and MPU9255 need the Full driver. Their
//! `<Chip>MagSource` enables the magnetometer itself, because the MPU drivers panic when
//! `mag()` is called without that.

use embedded_hal::delay::DelayNs;
use embedded_hal::i2c::I2c;
use periph::chips::imu::bno055::Bno055Full;
use periph::chips::imu::icm20948::{Icm20948Error, Icm20948Full, Icm20948Minimal};
use periph::chips::imu::lsm6dsl::{Lsm6dslError, Lsm6dslMinimal};
use periph::chips::imu::mpu6050::MPU6050Minimal;
use periph::chips::imu::mpu9250::{Mpu9250Full, Mpu9250Minimal};
use periph::chips::imu::mpu9255::{Mpu9255Full, Mpu9255Minimal};
use periph::chips::imu::qmi8658a::{Qmi8658aError, Qmi8658aMinimal};

use super::{bus, vector, ChipSource, UT};
use crate::{Clock, ErrorCode, Quality};

macro_rules! imu {
    (
        $(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident,
        |$e:ident| $map:expr, $err:ty
    ) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Acceleration, ""), (AngularRate, "")],
            measure: |drv, _state, _| {
                let a = drv.accel().map_err(|$e| $map)?;
                let g = drv.gyro().map_err(|$e| $map)?;
                Ok(([vector(a, 1.0), vector(g, 1.0)], Quality::Ok))
            }
        }
        impl<I2C: I2c, C: Clock> ChipSource<$marker, $drv<I2C>, (), C, 2> {
            /// Construct the periph driver and the source on top of it. The delay is only
            /// needed during construction.
            pub fn new(
                i2c: I2C,
                addr: u8,
                delay: &mut impl DelayNs,
                clock: C,
            ) -> Result<Self, $err> {
                Ok(Self::from_driver($drv::new(i2c, addr, delay)?, clock))
            }
        }
    };
}

imu!(
    /// ICM20948: acceleration, angular rate.
    Icm20948Source,
    Icm20948,
    Icm20948Minimal,
    |e| bus(e),
    Icm20948Error<I2C::Error>
);
imu!(
    /// LSM6DSL: acceleration, angular rate.
    Lsm6dslSource,
    Lsm6dsl,
    Lsm6dslMinimal,
    |e| match e {
        Lsm6dslError::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    Lsm6dslError<I2C::Error>
);
imu!(
    /// MPU6050: acceleration, angular rate.
    Mpu6050Source,
    Mpu6050,
    MPU6050Minimal,
    |e| bus(e),
    I2C::Error
);
imu!(
    /// MPU9250: acceleration, angular rate.
    Mpu9250Source,
    Mpu9250,
    Mpu9250Minimal,
    |e| bus(e),
    I2C::Error
);
imu!(
    /// MPU9255: acceleration, angular rate.
    Mpu9255Source,
    Mpu9255,
    Mpu9255Minimal,
    |e| bus(e),
    I2C::Error
);
imu!(
    /// QMI8658A: acceleration, angular rate.
    Qmi8658aSource,
    Qmi8658a,
    Qmi8658aMinimal,
    |e| match e {
        Qmi8658aError::Timeout => ErrorCode::Timeout,
        _ => ErrorCode::Bus,
    },
    Qmi8658aError<I2C::Error>
);

source! {
    /// ICM20948 with its magnetometer: acceleration, angular rate, magnetic flux density.
    /// A magnetometer overflow gives `Error` / `Range`.
    Icm20948MagSource<I2C: I2c> = Icm20948Mag(Icm20948Full<I2C>, ());
    interval_ms: 0,
    quantities: [(Acceleration, ""), (AngularRate, ""), (MagneticFlux, "")],
    measure: |drv, _state, _| {
        let a = drv.accel().map_err(bus)?;
        let g = drv.gyro().map_err(bus)?;
        let m = drv.mag().map_err(|e| match e {
            Icm20948Error::MagOverflow => ErrorCode::Range,
            Icm20948Error::AuxTimeout => ErrorCode::Timeout,
            _ => ErrorCode::Bus,
        })?;
        Ok(([vector(a, 1.0), vector(g, 1.0), vector(m, UT)], Quality::Ok))
    }
}
impl<I2C: I2c, C: Clock> ChipSource<Icm20948Mag, Icm20948Full<I2C>, (), C, 3> {
    /// Enable the magnetometer of `driver` and wrap the driver.
    pub fn enable(
        mut driver: Icm20948Full<I2C>,
        delay: &mut impl DelayNs,
        clock: C,
    ) -> Result<Self, Icm20948Error<I2C::Error>> {
        driver.enable_mag(delay)?;
        Ok(Self::from_driver(driver, clock))
    }
}

macro_rules! mpu_mag {
    ($(#[$doc:meta])* $name:ident, $marker:ident, $drv:ident) => {
        source! {
            $(#[$doc])*
            $name<I2C: I2c> = $marker($drv<I2C>, ());
            interval_ms: 0,
            quantities: [(Acceleration, ""), (AngularRate, ""), (MagneticFlux, "")],
            measure: |drv, _state, _| {
                let a = drv.accel().map_err(bus)?;
                let g = drv.gyro().map_err(bus)?;
                let m = drv.mag().map_err(bus)?;
                Ok(([vector(a, 1.0), vector(g, 1.0), vector(m, UT)], Quality::Ok))
            }
        }
        impl<I2C: I2c, C: Clock> ChipSource<$marker, $drv<I2C>, (), C, 3> {
            /// Enable the magnetometer of `driver` and wrap the driver. `bits` and `mode` are
            /// the arguments of the driver's `enable_mag()`.
            pub fn enable(
                mut driver: $drv<I2C>,
                bits: u8,
                mode: u8,
                delay: &mut impl DelayNs,
                clock: C,
            ) -> Result<Self, I2C::Error> {
                driver.enable_mag(bits, mode, delay)?;
                Ok(Self::from_parts(driver, (), clock))
            }
        }
    };
}

mpu_mag!(
    /// MPU9250 with its magnetometer: acceleration, angular rate, magnetic flux density.
    /// Create it with `enable()`.
    Mpu9250MagSource,
    Mpu9250Mag,
    Mpu9250Full
);
mpu_mag!(
    /// MPU9255 with its magnetometer: acceleration, angular rate, magnetic flux density.
    /// Create it with `enable()`.
    Mpu9255MagSource,
    Mpu9255Mag,
    Mpu9255Full
);

source! {
    /// BNO055: acceleration, magnetic flux density. Uses the Full driver.
    Bno055Source<I2C: I2c> = Bno055(Bno055Full<I2C>, ());
    interval_ms: 0,
    quantities: [(Acceleration, ""), (MagneticFlux, "")],
    measure: |drv, _state, _| {
        let a = drv.acceleration().map_err(bus)?;
        let m = drv.magnetic_field().map_err(bus)?;
        Ok(([vector(a, 1.0), vector(m, UT)], Quality::Ok))
    }
}
impl<I2C: I2c, C: Clock> ChipSource<Bno055, Bno055Full<I2C>, (), C, 2> {
    /// Construct the periph driver and the source on top of it. The delay is only needed
    /// during construction.
    pub fn new(
        i2c: I2C,
        addr: u8,
        delay: &mut impl DelayNs,
        clock: C,
    ) -> Result<Self, periph::chips::imu::bno055::Bno055Error<I2C::Error>> {
        Ok(Self::from_driver(Bno055Full::new(i2c, addr, delay)?, clock))
    }
}
