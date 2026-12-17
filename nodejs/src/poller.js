'use strict';
// Minimal-stage composite: Poller. See specs/composite.md.

const { ticksMs, ticksAdd, ticksDiff, sleepMs } = require('./model');

function periodMs(seconds) {
    // The absolute 0.001 ms keeps binary rounding from adding a whole millisecond.
    return Math.max(1, Math.ceil(1000 * seconds - 0.001));
}

function checkPeriod(periodS) {
    if (!(periodS > 0 && Number.isFinite(periodS))) throw new RangeError('periodS must be > 0');
}

/**
 * Async iterator over the readings of a source at a fixed, drift-free period:
 * `for await (const reading of new Poller(source, 1)) { ... }`.
 *
 * A Sensor yields all its readings per slot, one by one, in the order of quantities().
 */
class Poller {
    /**
     * @param {import('./source').Sensor|import('./source').ScalarSource} source
     * @param {number} periodS - Period in seconds, > 0; raised to source.minInterval() if shorter.
     * @param {object} [options]
     * @param {() => number} [options.clock] - Returns ms in the domain of ticksMs().
     * @param {(ms: number) => Promise<void>} [options.sleep] - Waits for an integer number of ms.
     */
    constructor(source, periodS, { clock = ticksMs, sleep = sleepMs } = {}) {
        checkPeriod(periodS);
        this._source = source;
        this._clock = clock;
        this._sleep = sleep;
        this._p = periodMs(Math.max(periodS, source.minInterval()));
        this._due = null;
        this._pending = [];
    }

    [Symbol.asyncIterator]() {
        return this;
    }

    /** @returns {Promise<IteratorResult<import('./model').Reading>>} Never done. */
    async next() {
        while (this._pending.length === 0) {
            await this._wait();
            const r = await this._source.read();
            this._pending = Array.isArray(r) ? r.slice() : [r];
        }
        return { value: this._pending.shift(), done: false };
    }

    async _wait() {
        if (this._due === null) {
            this._due = this._clock();
            return;
        }
        const p = this._p;
        this._due = ticksAdd(this._due, p);
        const late = ticksDiff(this._clock(), this._due);
        if (late < 0) await this._sleep(-late);
        else if (late >= p) this._due = ticksAdd(this._due, Math.floor(late / p) * p);
    }
}

module.exports = { Poller, periodMs, checkPeriod };
