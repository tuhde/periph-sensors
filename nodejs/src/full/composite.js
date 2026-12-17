'use strict';
// Full-stage composites: RedundantSensor, DerivedSensor, Scheduler. See specs/composite.md.

const { ErrorCode } = require('../errors');
const { median } = require('../filters');
const { Quantity, Quality, Reading, ticksMs, ticksAdd, ticksDiff, sleepMs } = require('../model');
const { periodMs, checkPeriod } = require('../poller');
const { ScalarSource, errorReading, serializer } = require('../source');

function oldest(readings) {
    let t = readings[0].tMs;
    for (const r of readings) {
        if (ticksDiff(r.tMs, t) < 0) t = r.tMs;
    }
    return t;
}

class Combined extends ScalarSource {
    constructor(sources) {
        super();
        this._sources = Array.from(sources);
        this._serial = serializer();
    }

    // Sources are read one after another: they often share a bus.
    async _readAll() {
        const readings = [];
        for (const s of this._sources) readings.push(await s.read());
        return readings;
    }

    async trigger() {
        for (const s of this._sources) await s.trigger();
    }

    isReady() {
        return this._sources.every((s) => s.isReady());
    }

    minInterval() {
        // The slowest input: once it has passed, every input measures again.
        return Math.max(0, ...this._sources.map((s) => s.minInterval()));
    }

    async close() {
        for (const s of this._sources) await s.close();
    }
}

/** Fuses several ScalarSources of one quantity and excludes the ones that keep failing. */
class RedundantSensor extends Combined {
    /**
     * @param {ScalarSource[]} sources - Sources of the same quantity.
     * @param {object} [options]
     * @param {'median'|'mean'|'weighted'} [options.strategy='median']
     * @param {?number[]} [options.weights=null] - One positive weight per source, for 'weighted'.
     * @param {?number} [options.maxDeviation=null] - Outlier threshold in the quantity's unit.
     * @param {number} [options.failAfter=3] - Consecutive bad reads before a source is excluded.
     * @param {number} [options.recoverAfter=3] - Consecutive good reads before it is readmitted.
     * @param {?number} [options.staleAfter=null] - Largest accepted age of a reading in seconds.
     * @param {() => number} [options.clock] - ms in the domain of the readings' tMs; used for the age.
     */
    constructor(sources, {
        strategy = 'median', weights = null, maxDeviation = null, failAfter = 3,
        recoverAfter = 3, staleAfter = null, clock = ticksMs,
    } = {}) {
        super(sources);
        const n = this._sources.length;
        if (n === 0) throw new RangeError('at least one source is required');
        const pairs = this._sources.map((s) => s.quantities()[0]);
        this._quantity = pairs[0][0];
        if (pairs.some(([q]) => q !== this._quantity)) {
            throw new RangeError('all sources must deliver the same quantity');
        }
        const equivalent = pairs.filter(([, c]) => c === 'equivalent').length;
        if (this._quantity === Quantity.CO2 && equivalent !== 0 && equivalent !== n) {
            throw new RangeError('equivalent CO2 cannot be mixed with other CO2 channels');
        }
        if (!['median', 'mean', 'weighted'].includes(strategy)) {
            throw new RangeError('strategy must be median, mean or weighted');
        }
        if (strategy === 'weighted'
            && (!weights || weights.length !== n || !Array.from(weights).every((w) => w > 0))) {
            throw new RangeError('weighted needs one positive weight per source');
        }
        if (maxDeviation !== null && !(maxDeviation >= 0)) throw new RangeError('maxDeviation must be >= 0');
        for (const v of [failAfter, recoverAfter]) {
            if (!Number.isInteger(v) || v < 1) throw new RangeError('failAfter and recoverAfter must be integers >= 1');
        }
        if (staleAfter !== null && !(staleAfter >= 0)) throw new RangeError('staleAfter must be >= 0');
        this._strategy = strategy;
        this._weights = weights ? Array.from(weights) : null;
        this._maxDev = maxDeviation;
        this._failAfter = failAfter;
        this._recoverAfter = recoverAfter;
        this._staleAfter = staleAfter;
        this._clock = clock;
        this._state = this._sources.map(() => ({
            bad: 0, good: 0, excluded: false, lastError: null, disagreed: false,
        }));
    }

    quantities() {
        return [[this._quantity, '']];
    }

    _isCandidate(r, now) {
        if (r.quality !== Quality.OK && r.quality !== Quality.SUSPECT) return false;
        if (!Number.isFinite(r.value)) return false;
        return this._staleAfter === null || ticksDiff(now, r.tMs) <= this._staleAfter * 1000;
    }

    _fuse(readings, used) {
        if (this._strategy === 'median') return median(used.map((i) => readings[i].value));
        let total = 0;
        let weight = 0;
        for (const i of used) {
            const w = this._strategy === 'weighted' ? this._weights[i] : 1;
            total += w * readings[i].value;
            weight += w;
        }
        return total / weight;
    }

    // Value to judge excluded sources by while all sources are excluded, or null.
    _recoveryReference(readings, cand) {
        const trusted = readings.filter((r, i) => cand[i] && !this._state[i].disagreed);
        if (trusted.length) return median(trusted.map((r) => r.value));
        const values = readings.filter((r, i) => cand[i]).map((r) => r.value);
        if (values.length) {
            const m = median(values);
            const agreeing = values.filter((v) => Math.abs(v - m) <= this._maxDev).length;
            if (2 * agreeing > readings.length) return m;
        }
        return null;
    }

    read() {
        return this._serial(async () => {
            const readings = await this._readAll();
            const now = this._clock();
            const cand = readings.map((r) => this._isCandidate(r, now));
            const active = [];
            readings.forEach((r, i) => {
                if (cand[i] && !this._state[i].excluded) active.push(i);
            });
            let outliers = [];
            if (this._maxDev !== null && active.length >= 3) {
                const m = median(active.map((i) => readings[i].value));
                outliers = active.filter((i) => Math.abs(readings[i].value - m) > this._maxDev);
            }
            const used = active.filter((i) => !outliers.includes(i));
            const value = used.length ? this._fuse(readings, used) : null;
            let reference = value;
            let trustedOnly = false;
            if (this._maxDev !== null && this._state.every((s) => s.excluded)) {
                reference = this._recoveryReference(readings, cand);
                trustedOnly = this._state.some((s, i) => cand[i] && !s.disagreed);
            }

            this._state.forEach((s, i) => {
                const r = readings[i];
                if (r.error !== null) s.lastError = r.error;
                const good = !s.excluded ? used.includes(i) : cand[i] && (this._maxDev === null
                    || (reference !== null && Math.abs(r.value - reference) <= this._maxDev
                        && !(trustedOnly && s.disagreed)));
                if (good) {
                    s.disagreed = false;
                    s.bad = 0;
                    s.good++;
                    if (s.excluded && s.good >= this._recoverAfter) s.excluded = false;
                } else {
                    if (cand[i] && (outliers.includes(i) || (s.excluded && value !== null))) s.disagreed = true;
                    s.good = 0;
                    s.bad++;
                    if (s.bad >= this._failAfter) s.excluded = true;
                }
            });

            if (value === null) return errorReading(this._quantity, '', now, ErrorCode.NOT_READY);
            let quality = Quality.OK;
            if (this._maxDev !== null && used.length === 2
                && Math.abs(readings[used[0]].value - readings[used[1]].value) > this._maxDev) {
                quality = Quality.SUSPECT;
            }
            return new Reading(value, this._quantity, oldest(used.map((i) => readings[i])), { quality });
        });
    }

    /**
     * @returns {Array<{state: 'OK'|'SUSPECT'|'EXCLUDED', bad: number, good: number,
     *   lastError: ?string}>} One entry per source.
     */
    health() {
        return this._state.map((s) => ({
            state: s.excluded ? 'EXCLUDED' : s.bad ? 'SUSPECT' : 'OK',
            bad: s.bad, good: s.good, lastError: s.lastError,
        }));
    }
}

/** A ScalarSource computed as `fn(...values)` from other ScalarSources. */
class DerivedSensor extends Combined {
    /**
     * @param {(...values: number[]) => number} fn - Called with one value per input, in order.
     * @param {ScalarSource[]} inputs - At least one.
     * @param {string} quantity - Quantity of the result.
     * @param {string} [channel=''] - Channel of the result.
     */
    constructor(fn, inputs, quantity, channel = '') {
        super(inputs);
        if (this._sources.length === 0) throw new RangeError('at least one input is required');
        this._fn = fn;
        this._quantity = quantity;
        this._channel = channel;
    }

    quantities() {
        return [[this._quantity, this._channel]];
    }

    read() {
        return this._serial(async () => {
            const readings = await this._readAll();
            const t = oldest(readings);
            const failed = readings.find((r) => r.quality === Quality.ERROR);
            if (failed) return errorReading(this._quantity, this._channel, t, failed.error);
            let value;
            try {
                value = this._fn(...readings.map((r) => r.value));
            } catch {
                value = NaN;
            }
            if (typeof value !== 'number' || Number.isNaN(value)) {
                return errorReading(this._quantity, this._channel, t, ErrorCode.RANGE);
            }
            return new Reading(value, this._quantity, t, {
                channel: this._channel, quality: Math.max(...readings.map((r) => r.quality)),
            });
        });
    }
}

/** Polls several sources, each at its own drift-free period. */
class Scheduler {
    /**
     * @param {object} [options]
     * @param {() => number} [options.clock] - Returns ms in the domain of ticksMs().
     * @param {(ms: number, options: {signal?: AbortSignal}) => Promise<void>} [options.sleep]
     *   Used by run(); should return early when the signal is aborted.
     */
    constructor({ clock = ticksMs, sleep = sleepMs } = {}) {
        this._clock = clock;
        this._sleep = sleep;
        this._entries = [];
        this._serial = serializer();
    }

    /**
     * Call `callback(reading)` for every reading of `source`, once per period. A callback
     * that returns a promise is awaited.
     */
    add(source, periodS, callback) {
        checkPeriod(periodS);
        this._entries.push({
            source, callback, due: null, p: periodMs(Math.max(periodS, source.minInterval())),
        });
    }

    /** Acquire every source that is due; resolve to the seconds until the next one is. */
    runOnce() {
        return this._serial(async () => {
            if (!this._entries.length) throw new RangeError('no sources added');
            for (const e of this._entries) {
                const now = this._clock();
                if (e.due === null) e.due = now;
                const late = ticksDiff(now, e.due);
                if (late < 0) continue;
                e.due = ticksAdd(e.due, (Math.floor(late / e.p) + 1) * e.p);
                const r = await e.source.read();
                for (const reading of Array.isArray(r) ? r : [r]) await e.callback(reading);
            }
            const now = this._clock();
            const wait = Math.min(...this._entries.map((e) => ticksDiff(e.due, now)));
            return Math.max(0, wait) / 1000;
        });
    }

    /**
     * Run until `signal` is aborted (forever without one), sleeping between acquisitions.
     * @param {{signal?: AbortSignal}} [options]
     */
    async run({ signal } = {}) {
        while (!(signal && signal.aborted)) {
            const ms = Math.round((await this.runOnce()) * 1000);
            // Behind schedule: still yield, or fast sources would starve timers and I/O.
            if (!ms) await new Promise((resolve) => setImmediate(resolve));
            else await this._sleep(ms, { signal });
        }
    }
}

module.exports = { RedundantSensor, DerivedSensor, Scheduler };
