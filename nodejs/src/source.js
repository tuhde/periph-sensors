'use strict';
// Sensor and ScalarSource interfaces and the mock source. See specs/source_interface.md.

const { ErrorCode, fromError } = require('./errors');
const { Quality, Reading, VECTORS, ticksMs, ticksAdd, ticksDiff } = require('./model');

/** Returns a function that runs the async `fn` calls given to it one after another. */
function serializer() {
    let tail = Promise.resolve();
    return (fn) => {
        const result = tail.then(fn);
        tail = result.then(() => {}, () => {});
        return result;
    };
}

function errorReading(quantity, channel, tMs, code) {
    const value = VECTORS.has(quantity) ? [NaN, NaN, NaN] : NaN;
    return new Reading(value, quantity, tMs, { channel, quality: Quality.ERROR, error: code });
}

/**
 * Base class of a device that delivers one or more readings per measurement.
 *
 * Subclasses implement quantities() and async _measure(tMs), and override minInterval() if
 * the device restricts its measurement rate.
 */
class Sensor {
    /** @param {{clock?: () => number}} [options] - clock returns ms in the domain of ticksMs(). */
    constructor({ clock = ticksMs } = {}) {
        this._clock = clock;
        this._last = null;
        this._lastT = 0;
        this._serial = serializer();
    }

    /** @returns {Array<[string, string]>} The (quantity, channel) pairs read() delivers, in order. */
    quantities() {
        throw new Error('quantities() is not implemented');
    }

    /**
     * Measure once; resolve to one Reading per entry of quantities(), all at `tMs`.
     * @param {number} tMs
     * @returns {Promise<Reading[]>}
     */
    async _measure(tMs) {
        throw new Error('_measure() is not implemented');
    }

    /**
     * Measurement failures give ERROR readings, not rejections. Concurrent calls are
     * serialised, so a device never sees two measurements at once.
     * @returns {Promise<Reading[]>}
     */
    read() {
        return this._serial(async () => {
            const now = this._clock();
            if (this._last !== null) {
                const age = ticksDiff(now, this._lastT);
                if (age >= 0 && age < this.minInterval() * 1000) return this._last.slice();
            }
            let readings;
            try {
                readings = await this._measure(now);
            } catch (err) {
                const code = fromError(err);
                readings = this.quantities().map(([q, c]) => errorReading(q, c, now, code));
            }
            this._last = readings;
            this._lastT = now;
            return readings.slice();
        });
    }

    /** Start a measurement. No-op by default. */
    async trigger() {}

    /** @returns {boolean} True if read() would not wait. */
    isReady() {
        return true;
    }

    /** @returns {number} Shortest time between two measurements in seconds; 0 if unrestricted. */
    minInterval() {
        return 0;
    }

    /** Release the source. Does not close the connection. */
    async close() {}

    /**
     * A source for one (quantity, channel) of this sensor: a Vector3Source for vector
     * quantities and a ScalarSource otherwise.
     * @throws {RangeError} If the sensor does not provide the pair.
     */
    channel(quantity, channel = '') {
        const index = this.quantities().findIndex(([q, c]) => q === quantity && c === channel);
        if (index < 0) throw new RangeError(`sensor does not provide ${quantity} '${channel}'`);
        return this._makeChannel(index);
    }

    _makeChannel(index) {
        if (VECTORS.has(this.quantities()[index][0])) {
            const { VectorChannel } = require('./full/source');
            return new VectorChannel(this, index);
        }
        return new Channel(this, index);
    }
}

/** Interface of a source whose read() resolves to a single scalar Reading. */
class ScalarSource {
    /** @returns {Array<[string, string]>} A one-element list with this source's (quantity, channel). */
    quantities() {
        throw new Error('quantities() is not implemented');
    }

    /** @returns {Promise<Reading>} */
    async read() {
        throw new Error('read() is not implemented');
    }

    /** Start a measurement. No-op by default. */
    async trigger() {}

    /** @returns {boolean} True if read() would not wait. */
    isReady() {
        return true;
    }

    /** @returns {number} Shortest time between two measurements in seconds; 0 if unrestricted. */
    minInterval() {
        return 0;
    }

    /** Release the source. Does not close the connection. */
    async close() {}
}

/** One reading of a Sensor as a source. */
class Channel extends ScalarSource {
    constructor(sensor, index) {
        super();
        this._sensor = sensor;
        this._index = index;
    }

    quantities() {
        return [this._sensor.quantities()[this._index]];
    }

    async read() {
        return (await this._sensor.read())[this._index];
    }

    trigger() {
        return this._sensor.trigger();
    }

    isReady() {
        return this._sensor.isReady();
    }

    minInterval() {
        return this._sensor.minInterval();
    }

    close() {
        return this._sensor.close();
    }
}

/**
 * A ScalarSource that replays given values, with a caller-controlled clock. After the last
 * value, every read() gives ERROR / NOT_READY.
 */
class MockSource extends ScalarSource {
    /**
     * @param {string} quantity - A Quantity constant.
     * @param {Array<number|string>} values - Numbers and ErrorCode constants, returned in order.
     * @param {string} [channel='']
     */
    constructor(quantity, values, channel = '') {
        super();
        this._quantity = quantity;
        this._channel = channel;
        this._values = Array.from(values);
        this._index = 0;
        this._now = 0;
    }

    /** @returns {number} Current clock value in ms. */
    now() {
        return this._now;
    }

    /** Move the clock forward by `ms`, an integer >= 0. */
    advance(ms) {
        if (!Number.isInteger(ms) || ms < 0) throw new RangeError('ms must be an integer >= 0');
        this._now = ticksAdd(this._now, ms);
    }

    quantities() {
        return [[this._quantity, this._channel]];
    }

    async read() {
        const v = this._index < this._values.length ? this._values[this._index++] : ErrorCode.NOT_READY;
        if (typeof v === 'string') return errorReading(this._quantity, this._channel, this._now, v);
        return new Reading(v, this._quantity, this._now, { channel: this._channel });
    }
}

module.exports = { Sensor, ScalarSource, Channel, MockSource, errorReading, serializer };
