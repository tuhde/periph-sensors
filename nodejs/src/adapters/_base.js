'use strict';
// Shared implementation of the chip sources. See specs/adapters.md.
//
// A chip source is described by its static `calls`: each driver method is called once per
// measurement and each output (key, quantity, channel, conversion) turns its result, or
// result[key], into one Reading.

const { ErrorCode } = require('../errors');
const { Quantity: Q, Quality, Reading, VECTORS, ticksMs } = require('../model');
const { Sensor, errorReading } = require('../source');

// Conversions to SI as [scale, offset].
const SI = [1, 0];
const C = [1, 273.15];
const PCT = [0.01, 0];
const HPA = [100, 0];
const G = [9.80665, 0];
const DPS = [Math.PI / 180, 0];
const UT = [1e-6, 0];
const MM = [0.001, 0];
const WH = [3600, 0];
const PPM = [1e-6, 0];
const PPB = [1e-9, 0];
const UGM3 = [1e-9, 0];
const MGM3 = [1e-6, 0];

/** A driver call that yields a single reading. */
function call(method, quantity, conv, channel = '', args = []) {
    return { method, args, outputs: [[null, quantity, channel, conv]] };
}

function toReading(raw, quantity, channel, conv, tMs) {
    const [scale, offset] = conv;
    let value;
    if (VECTORS.has(quantity)) {
        // periph returns vectors as [x, y, z] or as {x, y, z}, depending on the driver.
        const axes = raw == null || Array.isArray(raw) ? raw : [raw.x, raw.y, raw.z];
        if (axes == null || axes.some((a) => a == null || Number.isNaN(a))) {
            return errorReading(quantity, channel, tMs, ErrorCode.RANGE);
        }
        value = [axes[0] * scale + offset, axes[1] * scale + offset, axes[2] * scale + offset];
    } else {
        if (raw == null || Number.isNaN(raw)) return errorReading(quantity, channel, tMs, ErrorCode.RANGE);
        value = raw * scale + offset;
    }
    return new Reading(value, quantity, tMs, { channel });
}

function markSuspect(readings) {
    for (const r of readings) {
        if (r.quality === Quality.OK) r.quality = Quality.SUSPECT;
    }
    return readings;
}

function loadDriverClass(path, name) {
    let module_;
    try {
        module_ = require(`periph/src/chips/${path}`);
    } catch (err) {
        if (err.code === 'MODULE_NOT_FOUND') {
            throw new Error(`cannot load periph/src/chips/${path}: is the periph package installed?`, { cause: err });
        }
        throw err;
    }
    return module_[name];
}

/**
 * Constructs a driver and waits until it is initialised. periph drivers start their
 * initialisation in one of three ways: an async init() (possibly backed by a promise the
 * constructor created), only such a promise, or an async method that the constructor calls
 * without awaiting it. The last kind is named in `initMethods`; without capturing its
 * promise, a chip that does not answer would end the process with an unhandled rejection.
 */
async function constructDriver(Base, initMethods, connection, args) {
    const pending = [];
    let constructing = true;
    const Driver = class extends Base {};
    for (const name of initMethods) {
        Driver.prototype[name] = function (...a) {
            const result = Base.prototype[name].apply(this, a);
            if (constructing && result && typeof result.then === 'function') {
                result.catch(() => {});
                pending.push(result);
            }
            return result;
        };
    }
    const driver = new Driver(connection, ...args);
    constructing = false;
    await Promise.all(pending);
    if (typeof driver.init === 'function') await driver.init();
    else if (driver._ready) await driver._ready;
    else if (driver._initPromise) await driver._initPromise;
    return driver;
}

/** Base class of the chip sources. */
class ChipSource extends Sensor {
    /**
     * Wrap an existing, initialised driver object (Minimal or Full).
     * @param {object} driver
     * @param {{clock?: () => number}} [options]
     */
    constructor(driver, options = {}) {
        super(options);
        if (driver == null) throw new TypeError('a driver is required; use create(connection) to construct one');
        this.driver = driver;
        this._calls = this.constructor.calls;
    }

    /**
     * Construct the chip's driver on a periph connection, wait for its initialisation and
     * return the source. Rejects if the driver cannot be initialised.
     * @param {object} connection - A periph connection.
     * @param {object} [options]
     * @param {Array} [options.driverArgs=[]] - Passed to the driver's constructor after the connection.
     * @param {() => number} [options.clock] - Returns ms in the domain of ticksMs().
     */
    static async create(connection, { driverArgs = [], ...options } = {}) {
        if (connection == null) throw new TypeError('a connection is required');
        const Base = loadDriverClass(this.path, this.driverClass);
        return new this(await constructDriver(Base, this.initMethods, connection, driverArgs), options);
    }

    quantities() {
        return this._calls.flatMap((c) => c.outputs.map(([, q, ch]) => [q, ch]));
    }

    minInterval() {
        return this.constructor.interval;
    }

    _convert(outputs, result, tMs) {
        return outputs.map(([key, q, c, conv]) =>
            toReading(key === null ? result : result == null ? null : result[key], q, c, conv, tMs));
    }

    async _measure(tMs) {
        const readings = [];
        for (const { method, args, outputs } of this._calls) {
            readings.push(...this._convert(outputs, await this.driver[method](...args), tMs));
        }
        return readings;
    }
}

/** Declare a source class. */
function chip(path, driverClass, calls, { interval = 0, initMethods = [], base = ChipSource } = {}) {
    const Source = class extends base {};
    Object.assign(Source, { path, driverClass, calls, interval, initMethods });
    return Source;
}

module.exports = {
    SI, C, PCT, HPA, G, DPS, UT, MM, WH, PPM, PPB, UGM3, MGM3,
    Q, call, chip, toReading, markSuspect, errorReading, ErrorCode, ticksMs, ChipSource,
};
