'use strict';
// Quantities, readings, quality flags, time helpers and display unit helpers.
// See specs/data_model.md.

/** Physical quantities. Values are always in the SI unit given here. */
const Quantity = Object.freeze({
    TEMPERATURE: 'TEMPERATURE',     // K
    HUMIDITY_REL: 'HUMIDITY_REL',   // ratio 0..1
    PRESSURE: 'PRESSURE',           // Pa
    ILLUMINANCE: 'ILLUMINANCE',     // lx
    IRRADIANCE: 'IRRADIANCE',       // W/m^2
    ACCELERATION: 'ACCELERATION',   // m/s^2, vector
    ANGULAR_RATE: 'ANGULAR_RATE',   // rad/s, vector
    MAGNETIC_FLUX: 'MAGNETIC_FLUX', // T, vector
    DISTANCE: 'DISTANCE',           // m
    VOLTAGE: 'VOLTAGE',             // V
    CURRENT: 'CURRENT',             // A
    POWER: 'POWER',                 // W
    ENERGY: 'ENERGY',               // J
    CO2: 'CO2',                     // mol/mol
    TVOC: 'TVOC',                   // mol/mol
    TVOC_MASS: 'TVOC_MASS',         // kg/m^3
    PM_MASS: 'PM_MASS',             // kg/m^3
    CHARGE_STATE: 'CHARGE_STATE',   // ratio 0..1
});

/** Quality of a reading, ordered from best to worst, so Math.max() is "worst of". */
const Quality = Object.freeze({ OK: 0, SUSPECT: 1, STALE: 2, ERROR: 3 });

const VECTORS = new Set([Quantity.ACCELERATION, Quantity.ANGULAR_RATE, Quantity.MAGNETIC_FLUX]);

/** One measured value. */
class Reading {
    /**
     * @param {number|number[]} value - In the quantity's SI unit; NaN when quality is ERROR.
     * @param {string} quantity - A Quantity constant.
     * @param {number} tMs - Integer monotonic milliseconds at acquisition.
     * @param {object} [fields]
     * @param {string} [fields.channel=''] - Distinguishes several values of one quantity.
     * @param {number} [fields.quality=Quality.OK] - A Quality constant.
     * @param {?number} [fields.tWall=null] - Unix time in seconds.
     * @param {?number} [fields.uncertainty=null] - 1 sigma in the unit of value.
     * @param {?string} [fields.error=null] - An ErrorCode when quality is ERROR.
     */
    constructor(value, quantity, tMs, {
        channel = '', quality = Quality.OK, tWall = null, uncertainty = null, error = null,
    } = {}) {
        this.value = value;
        this.quantity = quantity;
        this.channel = channel;
        this.tMs = tMs;
        this.tWall = tWall;
        this.quality = quality;
        this.uncertainty = uncertainty;
        this.error = error;
    }
}

/** @returns {number} Current monotonic time in integer ms. */
function ticksMs() {
    return Math.floor(performance.now());
}

// Node's monotonic clock does not wrap; the helpers exist for parity with the other ports.
/** @returns {number} `t` shifted by `ms`. */
function ticksAdd(t, ms) {
    return t + ms;
}

/** @returns {number} Signed `a - b` in ms. */
function ticksDiff(a, b) {
    return a - b;
}

// Longest delay setTimeout accepts; anything larger fires after 1 ms.
const MAX_TIMEOUT_MS = 2147483647;

/** Default sleep of Poller and Scheduler. Resolves early, and clears its timer, on abort. */
async function sleepMs(ms, { signal } = {}) {
    while (ms > 0 && !(signal && signal.aborted)) {
        const step = Math.min(ms, MAX_TIMEOUT_MS);
        await new Promise((resolve) => {
            const done = () => {
                clearTimeout(timer);
                if (signal) signal.removeEventListener('abort', done);
                resolve();
            };
            const timer = setTimeout(done, step);
            if (signal) signal.addEventListener('abort', done, { once: true });
        });
        ms -= step;
    }
}

/** Kelvin to degrees Celsius, for display. */
const celsius = (k) => k - 273.15;
/** Degrees Celsius to kelvin. */
const kelvin = (c) => c + 273.15;
/** Ratio to percent, for display. */
const percent = (ratio) => ratio * 100;
/** Pascal to hectopascal, for display. */
const hectopascal = (pa) => pa / 100;
/** Ratio to parts per million, for display. */
const ppm = (ratio) => ratio * 1e6;
/** Ratio to parts per billion, for display. */
const ppb = (ratio) => ratio * 1e9;
/** kg/m^3 to micrograms per m^3, for display. */
const ugPerM3 = (kgM3) => kgM3 * 1e9;

module.exports = {
    Quantity, Quality, Reading, VECTORS,
    ticksMs, ticksAdd, ticksDiff, sleepMs,
    celsius, kelvin, percent, hectopascal, ppm, ppb, ugPerM3,
};
