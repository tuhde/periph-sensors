'use strict';
/** Sources for the periph light chips: illuminance and UV irradiance. */

const { SI, Q, call, chip, ChipSource } = require('./_base');

const lux = (method) => [call(method, Q.ILLUMINANCE, SI)];
const light = (file, cls, calls, options) => chip(`light/${file}`, cls, calls, options);

/**
 * VEML6070: UVA irradiance on channel "uva". Uses the Full driver; the connection of the MSB
 * address goes into `driverArgs`. `rsetKohm` (default 300) is the RSET resistor in kOhm.
 */
class Veml6070Base extends ChipSource {
    constructor(driver, { rsetKohm = 300, ...options } = {}) {
        super(driver, options);
        this._calls = [call('readIrradiance', Q.IRRADIANCE, SI, 'uva', [rsetKohm])];
    }
}

module.exports = {
    Apds9930Source: light('apds-9930', 'APDS9930Minimal', lux('lux'), { initMethods: ['_init'] }),
    Max44009Source: light('max44009', 'MAX44009Minimal', lux('lux')),
    Bh1750Source: light('bh1750', 'BH1750Minimal', lux('read')),
    Tsl2591Source: light('tsl2591', 'TSL2591Minimal', lux('read')),
    Tsl2561Source: light('tsl2561', 'TSL2561Minimal', lux('readLux')),
    Veml7700Source: light('veml7700', 'VEML7700Minimal', lux('readLux')),
    Vcnl4040Source: light('vcnl4040', 'VCNL4040Minimal', lux('readLux')),
    Vcnl4200Source: light('vcnl4200', 'VCNL4200Minimal', lux('readLux')),
    Veml6070Source: light('veml6070', 'VEML6070Full', [], { base: Veml6070Base }),
    Veml6075Source: light('veml6075', 'VEML6075Full', [
        call('readUvaIrradiance', Q.IRRADIANCE, SI, 'uva'),
        call('readUvbIrradiance', Q.IRRADIANCE, SI, 'uvb'),
    ]),
};
