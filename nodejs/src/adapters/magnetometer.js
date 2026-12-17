'use strict';
/** Sources for the periph magnetometers: magnetic flux density. */

const { SI, UT, Q, call, chip } = require('./_base');

const field = [call('readField', Q.MAGNETIC_FLUX, UT)];

module.exports = {
    Ak8975Source: chip('magnetometer/ak8975', 'AK8975Minimal', field),
    Ist8310Source: chip('magnetometer/ist8310', 'IST8310Minimal', field),
    Mag3110Source: chip('magnetometer/mag3110', 'MAG3110Minimal', field),
    // An axis in overflow is null and gives ERROR / RANGE.
    Hmc5883lSource: chip('magnetometer/hmc5883l', 'HMC5883LMinimal',
        [call('magneticField', Q.MAGNETIC_FLUX, SI)], { initMethods: ['_initMinimal'] }),
};
