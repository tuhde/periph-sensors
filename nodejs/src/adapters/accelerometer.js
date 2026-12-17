'use strict';
/** Sources for the periph accelerometers, including the accelerometer/magnetometer combos. */

const { G, UT, Q, call, chip } = require('./_base');

const read = [call('read', Q.ACCELERATION, G)];
const acc = (file, cls, calls, initMethods = []) => chip(`accelerometer/${file}`, cls, calls, { initMethods });

module.exports = {
    Adxl345Source: acc('adxl345', 'ADXL345Minimal', read, ['_init']),
    Adxl362Source: acc('adxl362', 'ADXL362Minimal', read, ['_init']),
    Bma150Source: acc('bma150', 'BMA150Minimal', read, ['_init']),
    Bma180Source: acc('bma180', 'BMA180Minimal', read, ['_init']),
    Lis3dhSource: acc('lis3dh', 'LIS3DHMinimal', read),
    Mma8451qSource: acc('mma8451q', 'MMA8451QMinimal', read),
    Fxos8700Source: acc('fxos8700', 'FXOS8700Minimal', [
        call('readAccel', Q.ACCELERATION, G), call('readMag', Q.MAGNETIC_FLUX, UT),
    ]),
    // The magnetometer has its own address: create(accelConnection, { driverArgs: [magConnection] }).
    Lsm303Source: acc('lsm303', 'LSM303Minimal', [
        call('readAcceleration', Q.ACCELERATION, G), call('readMagnetic', Q.MAGNETIC_FLUX, UT),
    ]),
};
