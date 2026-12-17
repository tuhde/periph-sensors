'use strict';
/** Sources for the periph IMUs. */

const { SI, UT, Q, call, chip, ChipSource } = require('./_base');

const motion = [call('accel', Q.ACCELERATION, SI), call('gyro', Q.ANGULAR_RATE, SI)];
const imu = (file, cls, calls, options) => chip(`imu/${file}`, cls, calls, options);

/** Adds mag() if the source wraps a Full driver on which enableMag() was called. */
class WithOptionalMag extends ChipSource {
    constructor(driver, options = {}) {
        super(driver, options);
        // periph has no public accessor for this state; enableMag() sets the flag.
        if (driver._magEnabled) this._calls = [...this._calls, call('mag', Q.MAGNETIC_FLUX, UT)];
    }
}

const withMag = { base: WithOptionalMag };
const withMagInit = { base: WithOptionalMag, initMethods: ['_init'] };

module.exports = {
    Icm20948Source: imu('icm20948', 'ICM20948Minimal', motion, withMag),
    Mpu9250Source: imu('mpu9250', 'MPU9250Minimal', motion, withMagInit),
    Mpu9255Source: imu('mpu9255', 'MPU9255Minimal', motion, withMagInit),
    Lsm6dslSource: imu('lsm6dsl', 'LSM6DSLMinimal', motion),
    Mpu6050Source: imu('mpu6050', 'MPU6050Minimal', motion, { initMethods: ['_init'] }),
    Qmi8658aSource: imu('qmi8658a', 'QMI8658AMinimal', motion),
    Bno055Source: imu('bno055', 'BNO055Full', [
        call('acceleration', Q.ACCELERATION, SI), call('magneticField', Q.MAGNETIC_FLUX, UT),
    ]),
};
