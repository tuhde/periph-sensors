'use strict';
// Filter base class and the Minimal-stage filters, Ema and Median. See specs/filters.md.

const { Quality, Reading } = require('./model');
const { ScalarSource, serializer } = require('./source');

/** Base of the ScalarSources that wrap another one. */
class Wrapper extends ScalarSource {
    constructor(source) {
        super();
        this._source = source;
        this._tMs = null;
        this._out = null;
        this._serial = serializer();
    }

    // A rate-limited source repeats its previous Reading until minInterval() has passed,
    // recognisable by its tMs. That is not a new sample.
    _isRepeat(r) {
        return this._out !== null && r.tMs === this._tMs && this._source.minInterval() > 0;
    }

    quantities() {
        return this._source.quantities();
    }

    trigger() {
        return this._source.trigger();
    }

    isReady() {
        return this._source.isReady();
    }

    minInterval() {
        return this._source.minInterval();
    }

    close() {
        return this._source.close();
    }
}

/**
 * Base class of single-output filters. Subclasses implement _step(x, tMs) and reset(), and
 * set `suspect` to true when the output of the last update() must be marked SUSPECT.
 */
class Filter {
    constructor() {
        this.suspect = false;
    }

    /** Consume one sample and return the output. NaN returns NaN and leaves the state alone. */
    update(x, tMs) {
        if (Number.isNaN(x)) return x;
        return this._step(x, tMs);
    }

    _step(x, tMs) {
        throw new Error('_step() is not implemented');
    }

    /** Return to the initial state. */
    reset() {
        throw new Error('reset() is not implemented');
    }

    /** Wrap a ScalarSource; the result is again a ScalarSource. */
    filter(source) {
        return new Filtered(this, source);
    }
}

class Filtered extends Wrapper {
    constructor(filter, source) {
        super(source);
        this._filter = filter;
    }

    read() {
        return this._serial(async () => {
            const r = await this._source.read();
            if (this._isRepeat(r)) return this._out;
            let out = r;
            if (r.quality !== Quality.ERROR) {
                const y = this._filter.update(r.value, r.tMs);
                let quality = r.quality;
                if (this._filter.suspect && !Number.isNaN(y)) quality = Math.max(quality, Quality.SUSPECT);
                out = new Reading(y, r.quantity, r.tMs, { ...r, quality });
            }
            this._tMs = r.tMs;
            this._out = out;
            return out;
        });
    }
}

function checkInt(name, value, low) {
    if (!Number.isSafeInteger(value) || value < low) {
        throw new RangeError(`${name} must be an integer >= ${low}`);
    }
}

function median(values) {
    const w = Float64Array.from(values).sort();
    const mid = w.length >> 1;
    return w.length % 2 ? w[mid] : (w[mid - 1] + w[mid]) / 2;
}

/** Exponential moving average: y0 = x0, then y = y + alpha * (x - y). */
class Ema extends Filter {
    /** @param {number} alpha - Smoothing factor, 0 < alpha <= 1. */
    constructor(alpha) {
        super();
        if (!(alpha > 0 && alpha <= 1)) throw new RangeError('alpha must be in (0, 1]');
        this._alpha = alpha;
        this._y = null;
    }

    _step(x) {
        this._y = this._y === null ? x : this._y + this._alpha * (x - this._y);
        return this._y;
    }

    reset() {
        this._y = null;
    }
}

/** Base of filters over a preallocated ring buffer of the last n samples. */
class Windowed extends Filter {
    constructor(n) {
        super();
        checkInt('n', n, 1);
        this._n = n;
        this._ring = new Float64Array(n);
        this._pos = 0;
        this._count = 0;
    }

    _push(x) {
        this._ring[this._pos] = x;
        this._pos = (this._pos + 1) % this._n;
        if (this._count < this._n) this._count++;
    }

    _window() {
        return this._ring.subarray(0, this._count);
    }

    reset() {
        this._pos = 0;
        this._count = 0;
        this.suspect = false;
    }
}

/**
 * Median of the last n samples (of the samples available while fewer have arrived). An even
 * count gives the mean of the two middle values.
 */
class Median extends Windowed {
    _step(x) {
        this._push(x);
        return median(this._window());
    }
}

module.exports = { Filter, Wrapper, Windowed, Ema, Median, checkInt, median };
