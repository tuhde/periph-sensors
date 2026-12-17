'use strict';
/** Sources for the periph gyroscopes: angular rate. */

const { DPS, SI, Q, call, chip } = require('./_base');

const gyro = (file, cls, method, conv, initMethods = []) =>
    chip(`gyroscope/${file}`, cls, [call(method, Q.ANGULAR_RATE, conv)], { initMethods });

module.exports = {
    Fxas21002cSource: gyro('fxas21002c', 'FXAS21002CMinimal', 'gyro', SI),
    L3gd20hSource: gyro('l3gd20h', 'L3GD20HMinimal', 'gyro', SI, ['_init']),
    L3g4200dSource: gyro('l3g4200d', 'L3G4200DMinimal', 'angularRate', SI, ['_init']),
    Itg3200Source: gyro('itg3200', 'ITG3200Minimal', 'readGyro', DPS),
};
