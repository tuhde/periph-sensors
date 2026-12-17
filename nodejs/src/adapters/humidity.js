'use strict';
/** Sources for the periph humidity chips: temperature and relative humidity. */

const { C, PCT, Q, chip } = require('./_base');

const read = (t, h) => [{ method: 'read', args: [], outputs: [
    [t, Q.TEMPERATURE, '', C], [h, Q.HUMIDITY_REL, '', PCT],
] }];
const pair = read(0, 1);
const keyed = read('temperature_c', 'humidity_pct');
const hum = (file, cls, calls, options) => chip(`humidity/${file}`, cls, calls, options);

module.exports = {
    Dht11Source: hum('dht11', 'DHT11Minimal', read('temperature', 'humidity'), { interval: 2 }),
    Hdc1008Source: hum('hdc1008', 'HDC1008Minimal', pair),
    Hdc1080Source: hum('hdc1080', 'HDC1080Minimal', pair),
    Htu21dfSource: hum('htu21df', 'HTU21DFMinimal', pair),
    Sht31Source: hum('sht31', 'SHT31Minimal', pair),
    Si7021Source: hum('si7021', 'Si7021Minimal', pair),
    Hs30xxSource: hum('hs30xx', 'HS30xxMinimal', keyed),
    Hs40xxSource: hum('hs40xx', 'HS40xxMinimal', keyed),
    Hts221Source: hum('hts221', 'HTS221Minimal', keyed),
    Htu31dSource: hum('htu31d', 'HTU31DMinimal', keyed),
    Shtc3Source: hum('shtc3', 'SHTC3Minimal', keyed),
};
