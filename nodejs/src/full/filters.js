'use strict';
// Full-stage filters, including rate changers and fixed-point variants. See specs/filters.md.

const { ErrorCode } = require('../errors');
const { Filter, Wrapper, Windowed, checkInt, median } = require('../filters');
const { Quality, Reading, ticksAdd, ticksDiff } = require('../model');
const { errorReading } = require('../source');

/** Arithmetic mean of the last n samples. */
class Mean extends Windowed {
    _step(x) {
        this._push(x);
        let sum = 0;
        for (const v of this._window()) sum += v;
        return sum / this._count;
    }
}

/**
 * Mean of the last n samples without the k lowest and k highest. While the window holds 2k
 * samples or fewer, the output is the median.
 */
class TrimmedMean extends Windowed {
    constructor(n, k) {
        super(n);
        checkInt('k', k, 0);
        this._k = k;
    }

    _step(x) {
        this._push(x);
        const c = this._count;
        const k = this._k;
        if (c <= 2 * k) return median(this._window());
        const w = Float64Array.from(this._window()).sort();
        let sum = 0;
        for (let i = k; i < c - k; i++) sum += w[i];
        return sum / (c - 2 * k);
    }
}

/** Replace outliers by the window median and mark them SUSPECT. */
class Hampel extends Windowed {
    /**
     * @param {number} n - Window size.
     * @param {object} [options]
     * @param {number} [options.nSigma=3] - Threshold in estimated standard deviations.
     * @param {number} [options.minSigma=0] - Lower bound of the estimate; about one step for
     *   quantised sensors.
     */
    constructor(n, { nSigma = 3, minSigma = 0 } = {}) {
        super(n);
        if (!(nSigma >= 0) || !(minSigma >= 0)) throw new RangeError('nSigma and minSigma must be >= 0');
        this._nSigma = nSigma;
        this._minSigma = minSigma;
    }

    _step(x) {
        this._push(x);
        const w = this._window();
        const m = median(w);
        const s = Math.max(1.4826 * median(w.map((v) => Math.abs(v - m))), this._minSigma);
        this.suspect = this._count >= 3 && Math.abs(x - m) > this._nSigma * s;
        return this.suspect ? m : x;
    }
}

/** Limit how fast the output follows the input. */
class RateLimiter extends Filter {
    /** @param {number} maxRate - Largest change of the output per second, >= 0. */
    constructor(maxRate) {
        super();
        if (!(maxRate >= 0)) throw new RangeError('maxRate must be >= 0');
        this._rate = maxRate;
        this._y = null;
        this._t = 0;
    }

    _limit(dtMs) {
        return this._rate * dtMs / 1000;
    }

    _step(x, tMs) {
        if (this._y === null) {
            this._y = x;
        } else {
            const limit = this._limit(Math.max(0, ticksDiff(tMs, this._t)));
            this._y += Math.max(-limit, Math.min(limit, x - this._y));
        }
        this._t = tMs;
        return this._y;
    }

    reset() {
        this._y = null;
        this._t = 0;
    }
}

/** Hold the output until the input differs from it by more than `width` (>= 0). */
class Deadband extends Filter {
    constructor(width) {
        super();
        if (!(width >= 0)) throw new RangeError('width must be >= 0');
        this._width = width;
        this._y = null;
    }

    _step(x) {
        if (this._y === null || Math.abs(x - this._y) > this._width) this._y = x;
        return this._y;
    }

    reset() {
        this._y = null;
    }
}

/** Two-level switch: 1 at or above `high`, 0 at or below `low`, unchanged in between. */
class Hysteresis extends Filter {
    constructor(low, high) {
        super();
        if (!(low <= high)) throw new RangeError('low must be <= high');
        this._low = low;
        this._high = high;
        this._state = null;
    }

    _step(x) {
        if (x >= this._high) this._state = 1;
        else if (x <= this._low || this._state === null) this._state = 0;
        return this._state;
    }

    reset() {
        this._state = null;
    }
}

/**
 * Running statistics (Welford). The output is the input. Properties: count, mean, variance
 * (sample variance), min, max; min and max are null before the first sample.
 */
class Stats extends Filter {
    constructor() {
        super();
        this.reset();
    }

    _step(x) {
        this.count++;
        const d = x - this.mean;
        this.mean += d / this.count;
        this._m2 += d * (x - this.mean);
        if (this.count === 1) {
            this.min = this.max = x;
        } else {
            this.min = Math.min(this.min, x);
            this.max = Math.max(this.max, x);
        }
        return x;
    }

    get variance() {
        return this.count > 1 ? this._m2 / (this.count - 1) : 0;
    }

    reset() {
        this.count = 0;
        this.mean = 0;
        this._m2 = 0;
        this.min = null;
        this.max = null;
    }
}

/** Least-squares slope, per second, of the last n samples. */
class Trend extends Windowed {
    constructor(n) {
        super(n);
        this._times = new Float64Array(n);
    }

    _step(x, tMs) {
        this._times[this._pos] = tMs;
        this._push(x);
        const c = this._count;
        if (c < 2) return 0;
        const oldest = this._times[c === this._n ? this._pos : 0];
        let mt = 0;
        let mx = 0;
        for (let i = 0; i < c; i++) {
            mt += ticksDiff(this._times[i], oldest) / 1000;
            mx += this._ring[i];
        }
        mt /= c;
        mx /= c;
        let num = 0;
        let den = 0;
        for (let i = 0; i < c; i++) {
            const dt = ticksDiff(this._times[i], oldest) / 1000 - mt;
            num += dt * (this._ring[i] - mx);
            den += dt * dt;
        }
        return den ? num / den : 0;
    }
}

/**
 * Base of filters that emit zero or more samples per input. Subclasses implement
 * _feed(x, tMs, quality) and _pop(), which returns the next pending {t, y, quality} or null.
 * Pending outputs are produced on demand.
 */
class RateChanger extends Filter {
    /**
     * Consume one sample.
     * @returns {Array<{t: number, y: number}>} The emitted samples, possibly none.
     */
    update(x, tMs) {
        const out = [];
        if (!Number.isNaN(x)) {
            this._feed(x, tMs, Quality.OK);
            for (let o = this._pop(); o !== null; o = this._pop()) out.push({ t: o.t, y: o.y });
        }
        return out;
    }

    filter(source) {
        return new RateChanged(this, source);
    }
}

class RateChanged extends Wrapper {
    constructor(filter, source) {
        super(source);
        this._filter = filter;
    }

    read() {
        return this._serial(async () => {
            let o = this._filter._pop();
            if (o === null) {
                const r = await this._source.read();
                if (this._isRepeat(r)) return this._out;
                this._tMs = r.tMs;
                if (r.quality === Quality.ERROR) {
                    this._out = r;
                    return r;
                }
                if (!Number.isNaN(r.value)) {
                    this._filter._feed(r.value, r.tMs, r.quality);
                    o = this._filter._pop();
                }
                if (o === null) {
                    const [q, c] = this.quantities()[0];
                    this._out = errorReading(q, c, r.tMs, ErrorCode.NOT_READY);
                    return this._out;
                }
            }
            const [quantity, channel] = this.quantities()[0];
            this._out = new Reading(o.y, quantity, o.t, { channel, quality: o.quality });
            return this._out;
        });
    }
}

/** Emit the mean of every m samples, stamped with the time of the newest. */
class Decimate extends RateChanger {
    constructor(m) {
        super();
        checkInt('m', m, 1);
        this._m = m;
        this.reset();
    }

    _feed(x, tMs, quality) {
        this._sum += x;
        this._count++;
        this._quality = Math.max(this._quality, quality);
        if (this._count === this._m) {
            this._ready = { t: tMs, y: this._sum / this._m, quality: this._quality };
            this._sum = 0;
            this._count = 0;
            this._quality = Quality.OK;
        }
    }

    _pop() {
        const o = this._ready;
        this._ready = null;
        return o;
    }

    reset() {
        this._sum = 0;
        this._count = 0;
        this._quality = Quality.OK;
        this._ready = null;
    }
}

/** Linear interpolation onto a grid of `periodMs` (integer >= 1) starting at the first sample. */
class Resample extends RateChanger {
    constructor(periodMs) {
        super();
        checkInt('periodMs', periodMs, 1);
        this._period = periodMs;
        this.reset();
    }

    _feed(x, tMs, quality) {
        if (this._cur === null) {
            this._first = true;
            this._due = ticksAdd(tMs, this._period);
        }
        this._prev = this._cur;
        this._cur = { t: tMs, y: x, quality };
    }

    _pop() {
        if (this._first) {
            this._first = false;
            return this._cur;
        }
        if (this._prev === null || ticksDiff(this._due, this._cur.t) > 0) return null;
        const a = this._prev;
        const b = this._cur;
        const t = this._due;
        const span = ticksDiff(b.t, a.t);
        const y = span === 0 ? b.y : a.y + (b.y - a.y) * ticksDiff(t, a.t) / span;
        this._due = ticksAdd(t, this._period);
        return { t, y, quality: Math.max(a.quality, b.quality) };
    }

    reset() {
        this._first = false;
        this._due = 0;
        this._prev = null;
        this._cur = null;
    }
}

/** Integer EMA on int32 samples. `alphaQ15` is alpha in Q15, 1..32768. */
class EmaFixed extends Filter {
    constructor(alphaQ15) {
        super();
        checkInt('alphaQ15', alphaQ15, 1);
        if (alphaQ15 > 32768) throw new RangeError('alphaQ15 must be <= 32768');
        this._alpha = BigInt(alphaQ15);
        this._s = null;
    }

    _step(x) {
        // The intermediates need 63 bits, more than a Number holds exactly.
        const xs = BigInt(x) << 15n;
        this._s = this._s === null ? xs : this._s + ((this._alpha * (xs - this._s)) >> 15n);
        return Number((this._s + 16384n) >> 15n);
    }

    reset() {
        this._s = null;
    }
}

/** Integer mean of the last n samples, halves rounded up. */
class MeanFixed extends Windowed {
    _step(x) {
        this._push(x);
        const c = this._count;
        // The sum of a long window of int32 values can exceed 2^53.
        let sum = 0n;
        for (const v of this._window()) sum += BigInt(v);
        const num = 2n * sum + BigInt(c);
        const den = 2n * BigInt(c);
        let q = num / den;
        if (num % den !== 0n && num < 0n) q -= 1n; // BigInt division truncates; the spec floors
        return Number(q);
    }
}

/** Integer median of the last n samples; an even count rounds the middle mean half up. */
class MedianFixed extends Windowed {
    _step(x) {
        this._push(x);
        const w = Float64Array.from(this._window()).sort();
        const mid = this._count >> 1;
        return this._count % 2 ? w[mid] : Math.floor((w[mid - 1] + w[mid] + 1) / 2);
    }
}

/** Integer rate limiter. `maxRate` is in sample units per second. */
class RateLimiterFixed extends RateLimiter {
    constructor(maxRate) {
        checkInt('maxRate', maxRate, 0);
        super(maxRate);
    }

    _limit(dtMs) {
        return Math.floor(this._rate * dtMs / 1000);
    }
}

/** Integer deadband. */
class DeadbandFixed extends Deadband {
    constructor(width) {
        checkInt('width', width, 0);
        super(width);
    }
}

module.exports = {
    Mean, TrimmedMean, Hampel, RateLimiter, Deadband, Hysteresis, Stats, Trend,
    Decimate, Resample,
    EmaFixed, MeanFixed, MedianFixed, RateLimiterFixed, DeadbandFixed,
};
