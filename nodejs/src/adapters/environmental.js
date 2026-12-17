'use strict';
/** Sources for the periph environmental chips: temperature, humidity, pressure. */

const { C, HPA, PCT, Q, call, chip } = require('./_base');

const aht = [{ method: 'read', args: [], outputs: [
    ['temperature_c', Q.TEMPERATURE, '', C], ['humidity_pct', Q.HUMIDITY_REL, '', PCT],
] }];
const bme = [
    call('temperature', Q.TEMPERATURE, C), call('humidity', Q.HUMIDITY_REL, PCT),
    call('pressure', Q.PRESSURE, HPA),
];
const env = (file, cls, calls, options) => chip(`environmental/${file}`, cls, calls, options);
const init = { initMethods: ['_init'] };

module.exports = {
    Aht10Source: env('aht10', 'AHT10Minimal', aht, { interval: 1 }),
    Aht20Source: env('aht20', 'AHT20Minimal', aht, { interval: 1 }),
    Aht21Source: env('aht21', 'AHT21Minimal', aht, { interval: 1, ...init }),
    Am2315Source: env('am2315', 'AM2315Minimal', aht, { interval: 2 }),
    Am2320Source: env('am2320', 'AM2320Minimal', aht, { interval: 2 }),
    Bme280Source: env('bme280', 'BME280Minimal', bme, init),
    Bme680Source: env('bme680', 'BME680Minimal', bme, init),
    Bme688Source: env('bme688', 'BME688Minimal', bme, init),
};
