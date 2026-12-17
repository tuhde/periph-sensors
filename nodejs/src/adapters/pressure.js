'use strict';
/** Sources for the periph pressure chips: pressure and temperature. */

const { C, HPA, SI, Q, call, chip } = require('./_base');

const pt = (conv) => [call('pressure', Q.PRESSURE, conv), call('temperature', Q.TEMPERATURE, C)];
const readPt = (conv) => [call('readPressure', Q.PRESSURE, conv), call('readTemperature', Q.TEMPERATURE, C)];
const keyed = [{ method: 'read', args: [], outputs: [
    ['pressure_pa', Q.PRESSURE, '', SI], ['temperature_c', Q.TEMPERATURE, '', C],
] }];
const p = (file, cls, calls, initMethods = []) => chip(`pressure/${file}`, cls, calls, { initMethods });

module.exports = {
    Bmp085Source: p('bmp085', 'BMP085Minimal', pt(SI), ['_readCalibration']),
    Bmp180Source: p('bmp180', 'BMP180Minimal', pt(SI), ['_readCalibration']),
    Bmp280Source: p('bmp280', 'BMP280Minimal', pt(HPA), ['_init']),
    Bmp384Source: p('bmp384', 'BMP384Minimal', pt(HPA), ['_init']),
    Bmp581Source: p('bmp581', 'BMP581Minimal', pt(SI), ['_init']),
    Lps22dfSource: p('lps22df', 'LPS22DFMinimal', pt(SI), ['_init']),
    Lps22hbSource: p('lps22hb', 'LPS22HBMinimal', pt(SI), ['_init']),
    Lps33hwSource: p('lps33hw', 'LPS33HWMinimal', pt(SI), ['_init']),
    Lps28dfwSource: p('lps28dfw', 'LPS28DFWMinimal', readPt(HPA), ['_init']),
    Mpl115a2Source: p('mpl115a2', 'MPL115A2Minimal', readPt(SI)),
    Mpl3115a2Source: p('mpl3115a2', 'MPL3115A2Minimal', readPt(SI)),
    Ms5607Source: p('ms5607', 'MS5607Minimal', keyed),
    Ms5611Source: p('ms5611', 'MS5611Minimal', keyed),
    Spl06Source: p('spl06', 'SPL06Minimal', keyed),
};
