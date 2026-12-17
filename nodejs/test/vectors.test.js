'use strict';
// Every file in testvectors/filters/ against the implementation. See specs/filters.md.

const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const f = require('../src/full');

const dir = path.join(__dirname, '../../testvectors/filters');

const make = {
    ema: (p) => new f.Ema(p.alpha),
    median: (p) => new f.Median(p.n),
    mean: (p) => new f.Mean(p.n),
    trimmed_mean: (p) => new f.TrimmedMean(p.n, p.k),
    hampel: (p) => new f.Hampel(p.n, { nSigma: p.n_sigma, minSigma: p.min_sigma }),
    rate_limiter: (p) => new f.RateLimiter(p.max_rate),
    deadband: (p) => new f.Deadband(p.width),
    hysteresis: (p) => new f.Hysteresis(p.low, p.high),
    decimate: (p) => new f.Decimate(p.m),
    resample: (p) => new f.Resample(p.period_ms),
    stats: () => new f.Stats(),
    trend: (p) => new f.Trend(p.n),
    ema_fixed: (p) => new f.EmaFixed(p.alpha_q15),
    mean_fixed: (p) => new f.MeanFixed(p.n),
    median_fixed: (p) => new f.MedianFixed(p.n),
    rate_limiter_fixed: (p) => new f.RateLimiterFixed(p.max_rate),
    deadband_fixed: (p) => new f.DeadbandFixed(p.width),
};

function close(actual, expected, exact, what) {
    if (expected === null) return assert.ok(Number.isNaN(actual), `${what}: expected NaN, got ${actual}`);
    if (exact) return assert.equal(actual, expected, what);
    const tol = Math.max(1e-9, 1e-9 * Math.abs(expected));
    assert.ok(Math.abs(actual - expected) <= tol, `${what}: expected ${expected}, got ${actual}`);
}

const files = fs.readdirSync(dir).filter((n) => n.endsWith('.json'));

test('vector files are present', () => {
    assert.ok(files.length >= Object.keys(make).length, `only ${files.length} files`);
});

for (const file of files) {
    const data = JSON.parse(fs.readFileSync(path.join(dir, file), 'utf8'));
    test(`golden vectors: ${data.filter}`, () => {
        assert.ok(make[data.filter], `filter ${data.filter} is not implemented`);
        const exact = data.arithmetic !== 'float';
        assert.ok(data.cases.length > 0);
        for (const c of data.cases) {
            const filter = make[data.filter](c.params);
            // The second pass checks that reset() restores the initial state.
            for (const pass of ['fresh', 'after reset']) {
                assert.equal(c.input.length, c.output.length);
                c.input.forEach((s, i) => {
                    const what = `${c.name} #${i} (${pass})`;
                    const want = c.output[i];
                    const got = filter.update(s.x === null ? NaN : s.x, s.t);
                    if (Array.isArray(want)) {
                        assert.equal(got.length, want.length, what);
                        want.forEach((w, k) => {
                            assert.equal(got[k].t, w.t, what);
                            close(got[k].y, w.y, exact, what);
                        });
                        return;
                    }
                    close(got, want.y, exact, what);
                    if ('suspect' in want && s.x !== null) assert.equal(filter.suspect, want.suspect, what);
                    if (data.filter === 'stats' && 'count' in want) {
                        assert.equal(filter.count, want.count, what);
                        for (const k of ['mean', 'variance', 'min', 'max']) {
                            if (want.count === 0 && (k === 'min' || k === 'max')) assert.equal(filter[k], null, what);
                            else close(filter[k], want[k], false, `${what} ${k}`);
                        }
                    }
                });
                filter.reset();
            }
        }
    });
}
