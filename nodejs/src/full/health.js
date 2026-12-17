'use strict';
// StuckDetector (Full stage). See specs/errors.md.

const { Wrapper, checkInt } = require('../filters');
const { Quality, Reading } = require('../model');

/**
 * Marks readings SUSPECT while the last n non-error values lie within epsilon of each other.
 * Like a filter, it is applied to a source: `new StuckDetector(20).filter(source)`.
 */
class StuckDetector {
    /**
     * @param {number} n - Number of values that must agree, integer >= 2.
     * @param {number} [epsilon=0] - Largest spread (max - min) that still counts as stuck.
     */
    constructor(n, epsilon = 0) {
        checkInt('n', n, 2);
        if (!(epsilon >= 0)) throw new RangeError('epsilon must be >= 0');
        this._n = n;
        this._epsilon = epsilon;
    }

    /** Wrap a ScalarSource; each wrapped source has its own history. */
    filter(source) {
        return new Watched(source, this._n, this._epsilon);
    }
}

class Watched extends Wrapper {
    constructor(source, n, epsilon) {
        super(source);
        this._n = n;
        this._epsilon = epsilon;
        this._ring = new Float64Array(n);
        this._pos = 0;
        this._count = 0;
    }

    read() {
        return this._serial(async () => {
            const r = await this._source.read();
            if (this._isRepeat(r)) return this._out;
            this._tMs = r.tMs;
            let out = r;
            if (r.quality !== Quality.ERROR && !Number.isNaN(r.value)) {
                this._ring[this._pos] = r.value;
                this._pos = (this._pos + 1) % this._n;
                if (this._count < this._n) this._count++;
                if (this._count === this._n && this._spread() <= this._epsilon) {
                    out = new Reading(r.value, r.quantity, r.tMs,
                        { ...r, quality: Math.max(r.quality, Quality.SUSPECT) });
                }
            }
            this._out = out;
            return out;
        });
    }

    _spread() {
        let min = this._ring[0];
        let max = min;
        for (const v of this._ring) {
            if (v < min) min = v;
            if (v > max) max = v;
        }
        return max - min;
    }
}

module.exports = { StuckDetector };
