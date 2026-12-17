'use strict';
/** Sources for the periph gas chips. */

const { ticksDiff } = require('../model');
const {
    C, MGM3, PCT, PPB, PPM, UGM3, Q, chip, markSuspect, errorReading, ErrorCode, ticksMs, ChipSource,
} = require('./_base');

const read = (...outputs) => [{ method: 'read', args: [], outputs }];
const eco2 = (key) => [key, Q.CO2, 'equivalent', PPM];
const scd = read(['co2_ppm', Q.CO2, '', PPM], ['temperature_c', Q.TEMPERATURE, '', C],
    ['humidity_rh', Q.HUMIDITY_REL, '', PCT]);
const gas = (file, cls, calls, options) => chip(`gas/${file}`, cls, calls, options);

/**
 * ENS160: validity 1 and 2 (warm-up, initial start-up) mark values SUSPECT; 3 gives NOT_READY.
 * periph's readAirQuality() throws while the validity is not 0, so during those phases there
 * is normally no value to mark and the readings are NOT_READY.
 */
class Ens160Base extends ChipSource {
    _notReady(tMs) {
        return this.quantities().map(([q, c]) => errorReading(q, c, tMs, ErrorCode.NOT_READY));
    }

    async _measure(tMs) {
        if (await this.driver.status() === 3) return this._notReady(tMs);
        let readings;
        try {
            readings = await super._measure(tMs);
        } catch (err) {
            if (await this.driver.status() !== 0) return this._notReady(tMs);
            throw err;
        }
        const status = await this.driver.status();
        if (status === 3) return this._notReady(tMs);
        return status ? markSuspect(readings) : readings;
    }
}

/**
 * SGP30: SUSPECT for the first 15 s after construction of the source. The chip's baseline
 * algorithm requires a read() every 1 s.
 */
class Sgp30Base extends ChipSource {
    constructor(driver, options = {}) {
        super(driver, options);
        this._start = (options.clock || ticksMs)();
        this._warm = false;
    }

    async _measure(tMs) {
        const readings = await super._measure(tMs);
        this._warm = this._warm || ticksDiff(tMs, this._start) >= 15000;
        return this._warm ? readings : markSuspect(readings);
    }
}

/** RRH46410: SUSPECT until the driver reports warmed_up. */
class Rrh46410Base extends ChipSource {
    async _measure(tMs) {
        const result = await this.driver.read();
        const readings = this._convert(this._calls[0].outputs, result, tMs);
        return result.warmed_up ? readings : markSuspect(readings);
    }
}

module.exports = {
    Ccs811Source: gas('ccs811', 'CCS811Minimal',
        read(eco2('eco2_ppm'), ['tvoc_ppb', Q.TVOC, '', PPB]), { interval: 1 }),
    Ens160Source: gas('ens160', 'ENS160Minimal',
        [{ method: 'readAirQuality', args: [], outputs: [eco2('eco2Ppm'), ['tvocPpb', Q.TVOC, '', PPB]] }],
        { interval: 1, initMethods: ['_init'], base: Ens160Base }),
    Sgp30Source: gas('sgp30', 'SGP30Minimal',
        read(eco2('co2eq_ppm'), ['tvoc_ppb', Q.TVOC, '', PPB]), { interval: 1, base: Sgp30Base }),
    Rrh46410Source: gas('rrh46410', 'RRH46410Minimal',
        read(eco2('eco2_ppm'), ['tvoc_mg_m3', Q.TVOC_MASS, '', MGM3]), { interval: 3, base: Rrh46410Base }),
    Rrh62000Source: gas('rrh62000', 'RRH62000Minimal', read(
        ['pm1_ug_m3', Q.PM_MASS, 'pm1', UGM3], ['pm2_5_ug_m3', Q.PM_MASS, 'pm2_5', UGM3],
        ['pm10_ug_m3', Q.PM_MASS, 'pm10', UGM3], ['tvoc', Q.TVOC_MASS, '', UGM3], eco2('eco2_ppm'),
        ['temperature_c', Q.TEMPERATURE, '', C], ['humidity_rh', Q.HUMIDITY_REL, '', PCT],
    ), { interval: 1 }),
    Scd30Source: gas('scd30', 'SCD30Minimal', scd, { interval: 2 }),
    Scd40Source: gas('scd40', 'SCD40Minimal', scd, { interval: 5 }),
    Scd41Source: gas('scd41', 'SCD41Minimal', scd, { interval: 5 }),
    Sps30Source: gas('sps30', 'SPS30Minimal', read(
        ['pm1_0', Q.PM_MASS, 'pm1', UGM3], ['pm2_5', Q.PM_MASS, 'pm2_5', UGM3],
        ['pm4_0', Q.PM_MASS, 'pm4', UGM3], ['pm10', Q.PM_MASS, 'pm10', UGM3],
    ), { interval: 1 }),
};
