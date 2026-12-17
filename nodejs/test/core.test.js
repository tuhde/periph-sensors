'use strict';
// Sources, wrappers, composites and health, without hardware.

const { test } = require('node:test');
const assert = require('node:assert/strict');
const f = require('../src/full');
const { ErrorCode, Quality, Quantity: Q } = f;

const mock = (values) => new f.MockSource(Q.TEMPERATURE, values);

class FakeSensor extends f.Sensor {
    constructor(interval = 0) {
        let now = 0;
        super({ clock: () => now });
        this.setNow = (t) => { now = t; };
        this.interval = interval;
        this.calls = 0;
        this.fail = null;
    }

    quantities() { return [[Q.TEMPERATURE, ''], [Q.ACCELERATION, '']]; }
    minInterval() { return this.interval; }

    async _measure(t) {
        await new Promise((resolve) => setImmediate(resolve));
        if (this.fail) throw this.fail;
        this.calls++;
        return [new f.Reading(this.calls, Q.TEMPERATURE, t), new f.Reading([1, 2, 3], Q.ACCELERATION, t)];
    }
}

test('Minimal entry point exports no Full names', () => {
    const m = require('../src');
    for (const name of ['Ema', 'Median', 'Poller', 'MockSource', 'Sensor']) assert.ok(m[name], name);
    for (const name of ['Mean', 'RedundantSensor', 'Scheduler', 'StuckDetector']) assert.ok(!(name in m), name);
});

test('unit helpers', () => {
    assert.equal(f.celsius(273.15), 0);
    assert.equal(f.kelvin(0), 273.15);
    assert.equal(f.percent(0.5), 50);
    assert.equal(f.hectopascal(101300), 1013);
});

test('error mapping', () => {
    assert.equal(f.fromError(new Error('SPL06 measurement timeout')), ErrorCode.TIMEOUT);
    assert.equal(f.fromError(new Error('operation timed out')), ErrorCode.TIMEOUT);
    assert.equal(f.fromError(Object.assign(new Error('x'), { code: 'ETIMEDOUT' })), ErrorCode.TIMEOUT);
    assert.equal(f.fromError(Object.assign(new Error('x'), { code: 'ENOTSUP' })), ErrorCode.NOT_SUPPORTED);
    assert.equal(f.fromError(new Error('CRC mismatch')), ErrorCode.BUS);
    assert.equal(f.fromError(null), ErrorCode.BUS);
});

test('isStale', () => {
    const r = new f.Reading(1, Q.TEMPERATURE, 1000);
    assert.ok(!f.isStale(r, 3000, 2));
    assert.ok(f.isStale(r, 3001, 2));
});

test('MockSource', async () => {
    const s = mock([1.5, ErrorCode.BUS]);
    let r = await s.read();
    assert.deepEqual([r.value, r.tMs, r.quality], [1.5, 0, Quality.OK]);
    s.advance(250);
    r = await s.read();
    assert.deepEqual([r.tMs, r.quality, r.error], [250, Quality.ERROR, ErrorCode.BUS]);
    r = await s.read();
    assert.equal(r.error, ErrorCode.NOT_READY);
    assert.throws(() => s.advance(-1), RangeError);
});

test('Sensor: min interval, channels and failures', async () => {
    const s = new FakeSensor(1);
    const temp = s.channel(Q.TEMPERATURE);
    const acc = s.channel(Q.ACCELERATION);
    assert.ok(acc instanceof f.Vector3Source);
    const [a, b] = await Promise.all([temp.read(), acc.read()]);
    assert.equal(s.calls, 1, 'concurrent channel reads share one measurement');
    assert.equal(a.value, 1);
    assert.deepEqual(b.value, [1, 2, 3]);
    s.setNow(999);
    assert.equal((await temp.read()).tMs, 0);
    s.setNow(1000);
    assert.equal((await temp.read()).value, 2);
    s.fail = new Error('nack');
    s.setNow(2000);
    const rs = await s.read();
    assert.deepEqual(rs.map((r) => r.error), ['BUS', 'BUS']);
    assert.ok(rs[1].value.length === 3 && rs[1].value.every(Number.isNaN));
    assert.throws(() => s.channel(Q.PRESSURE), RangeError);
});

test('a wrapped filter passes errors through and ignores repeated readings', async () => {
    const m = mock([10, ErrorCode.TIMEOUT, 20]);
    const src = new f.Ema(0.5).filter(m);
    assert.equal((await src.read()).value, 10);
    assert.equal((await src.read()).error, ErrorCode.TIMEOUT);
    assert.equal((await src.read()).value, 15);

    const s = new FakeSensor(1);
    const stats = new f.Stats();
    const wrapped = stats.filter(s.channel(Q.TEMPERATURE));
    await wrapped.read();
    await wrapped.read();
    assert.equal(stats.count, 1);
    s.setNow(1000);
    await wrapped.read();
    assert.equal(stats.count, 2);
});

test('Hampel marks the wrapped reading SUSPECT', async () => {
    const src = new f.Hampel(5, { minSigma: 0.1 }).filter(mock([20, 20, 20, 99]));
    for (let i = 0; i < 3; i++) assert.equal((await src.read()).quality, Quality.OK);
    const r = await src.read();
    assert.deepEqual([r.value, r.quality], [20, Quality.SUSPECT]);
});

test('wrapped Decimate', async () => {
    const m = mock([1, 3, ErrorCode.BUS]);
    const src = new f.Decimate(2).filter(m);
    assert.equal((await src.read()).error, ErrorCode.NOT_READY);
    m.advance(100);
    const r = await src.read();
    assert.deepEqual([r.value, r.tMs], [2, 100]);
    assert.equal((await src.read()).error, ErrorCode.BUS);
});

test('wrapped Resample drains pending outputs before reading again', async () => {
    const m = mock([0, 30, 99]);
    const src = new f.Resample(100).filter(m);
    assert.equal((await src.read()).value, 0);
    m.advance(300);
    for (const [t, y] of [[100, 10], [200, 20], [300, 30]]) {
        const r = await src.read();
        assert.deepEqual([r.tMs, r.value], [t, y]);
    }
    assert.equal(m._index, 2);
});

test('invalid parameters throw', () => {
    for (const fn of [
        () => new f.Ema(0), () => new f.Ema(1.1), () => new f.Median(0), () => new f.Mean(1.5),
        () => new f.TrimmedMean(5, -1), () => new f.Hampel(5, { nSigma: -1 }),
        () => new f.RateLimiter(-1), () => new f.Deadband(NaN), () => new f.Hysteresis(2, 1),
        () => new f.Decimate(0), () => new f.Resample(0), () => new f.EmaFixed(32769),
        () => new f.RateLimiterFixed(0.5), () => new f.DeadbandFixed(-1),
        () => new f.StuckDetector(1), () => new f.Poller(mock([]), 0),
        () => new f.RedundantSensor([]),
        () => new f.RedundantSensor([mock([])], { strategy: 'weighted' }),
        () => new f.RedundantSensor([mock([]), new f.MockSource(Q.PRESSURE, [])]),
        () => new f.RedundantSensor([new f.MockSource(Q.CO2, []), new f.MockSource(Q.CO2, [], 'equivalent')]),
    ]) assert.throws(fn, RangeError, String(fn));
});

test('fixed point at the int32 limits', () => {
    const e = new f.EmaFixed(32768);
    assert.equal(e.update(-2147483648, 0), -2147483648);
    assert.equal(e.update(2147483647, 1), 2147483647);
    assert.equal(e.update(-2147483648, 2), -2147483648);
    const m = new f.MeanFixed(2);
    m.update(-3, 0);
    assert.equal(m.update(-2, 1), -2);
});

test('StuckDetector', async () => {
    const src = new f.StuckDetector(3, 0.1).filter(mock([5, 5.05, ErrorCode.BUS, 5.1, 7]));
    const q = [];
    for (let i = 0; i < 5; i++) q.push((await src.read()).quality);
    assert.deepEqual(q, [Quality.OK, Quality.OK, Quality.ERROR, Quality.SUSPECT, Quality.OK]);
});

test('Poller: drift-free, skips missed slots, yields all readings of a Sensor', async () => {
    let now = 0;
    const slept = [];
    const src = mock([1, 2, 3, 4]);
    const p = new f.Poller(src, 1, { clock: () => now, sleep: async (ms) => { slept.push(ms); now += ms; } });
    await p.next();
    now = 3400;
    assert.equal((await p.next()).value.value, 2);
    assert.deepEqual(slept, []);
    await p.next();
    assert.deepEqual(slept, [600]);
    assert.equal(now, 4000);

    const s = new FakeSensor();
    const got = [];
    for await (const r of new f.Poller(s, 1)) {
        got.push(r.quantity);
        if (got.length === 2) break;
    }
    assert.deepEqual(got, [Q.TEMPERATURE, Q.ACCELERATION]);
    assert.equal(s.calls, 1);
});

test('Poller period in ms', () => {
    const { periodMs } = require('../src/poller');
    assert.equal(periodMs(3600), 3600000);
    assert.equal(periodMs(0.0011), 2);
    assert.equal(periodMs(1.001), 1001);
    assert.equal(periodMs(1e-9), 1);
});

test('RedundantSensor: fuse, exclude and readmit', async () => {
    const bad = ErrorCode.BUS;
    const r = new f.RedundantSensor([
        mock([20, 20, 20, 20, 20]), mock([21, 21, 21, 21, 21]), mock([bad, bad, 22, 22, 22]),
    ], { failAfter: 2, recoverAfter: 2, clock: () => 0 });
    assert.equal((await r.read()).value, 20.5);
    assert.equal(r.health()[2].state, 'SUSPECT');
    await r.read();
    assert.equal(r.health()[2].state, 'EXCLUDED');
    assert.equal(r.health()[2].lastError, bad);
    assert.equal((await r.read()).value, 20.5);
    assert.equal((await r.read()).value, 20.5);
    assert.equal(r.health()[2].state, 'OK');
    assert.equal((await r.read()).value, 21);
});

test('RedundantSensor: strategies, outliers, disagreement of two, staleness', async () => {
    const opts = { clock: () => 0 };
    const make = (vals, o) => new f.RedundantSensor(vals.map((v) => mock([v])), { ...opts, ...o });
    assert.equal((await make([1, 2, 6], { strategy: 'mean' }).read()).value, 3);
    assert.equal((await make([1, 5], { strategy: 'weighted', weights: [3, 1] }).read()).value, 2);
    assert.equal((await make([20, 21, 90], { maxDeviation: 2 }).read()).value, 20.5);
    assert.equal((await make([20, 30], { maxDeviation: 2 }).read()).quality, Quality.SUSPECT);
    assert.equal((await make([20, 30], {}).read()).quality, Quality.OK);
    assert.equal((await make([20], { staleAfter: 1, clock: () => 5000 }).read()).error, ErrorCode.NOT_READY);
});

test('RedundantSensor: recovers after all sources were excluded', async () => {
    const e = ErrorCode.TIMEOUT;
    const r = new f.RedundantSensor([mock([e, 20, 20, 20]), mock([e, e, 20, 20])],
        { failAfter: 1, recoverAfter: 2, maxDeviation: 1, clock: () => 0 });
    for (let i = 0; i < 3; i++) assert.equal((await r.read()).quality, Quality.ERROR);
    assert.equal((await r.read()).value, 20);
    assert.deepEqual(r.health().map((h) => h.state), ['OK', 'OK']);
});

test('RedundantSensor: a lone source excluded for disagreeing is not readmitted', async () => {
    const e = ErrorCode.BUS;
    const r = new f.RedundantSensor([
        mock([20, e, e, e]), mock([20, e, e, e]), mock([90, 90, 90, 90]),
    ], { failAfter: 1, recoverAfter: 1, maxDeviation: 1, clock: () => 0 });
    for (let i = 0; i < 4; i++) await r.read();
    assert.equal(r.health()[2].state, 'EXCLUDED');
});

test('DerivedSensor', async () => {
    const make = (fn, a, b) => new f.DerivedSensor(fn, [mock([a]), mock([b])], Q.TEMPERATURE, 'd');
    let r = await make((x, y) => x - y, 5, 2).read();
    assert.deepEqual([r.value, r.channel, r.quality], [3, 'd', Quality.OK]);
    r = await make((x, y) => x - y, 5, ErrorCode.TIMEOUT).read();
    assert.equal(r.error, ErrorCode.TIMEOUT);
    r = await make(() => NaN, 5, 2).read();
    assert.equal(r.error, ErrorCode.RANGE);
    r = await make(() => { throw new Error('no'); }, 5, 2).read();
    assert.equal(r.error, ErrorCode.RANGE);
});

test('Scheduler: each source at its own period', async () => {
    let now = 0;
    const seen = [];
    const s = new f.Scheduler({ clock: () => now });
    s.add(mock([1, 2, 3]), 1, (r) => seen.push(['a', now, r.value]));
    s.add(mock([10, 20]), 2.5, (r) => seen.push(['b', now, r.value]));
    assert.equal(await s.runOnce(), 1);
    now = 1000;
    assert.equal(await s.runOnce(), 1);
    now = 2500;
    assert.equal(await s.runOnce(), 0.5);
    assert.deepEqual(seen, [['a', 0, 1], ['b', 0, 10], ['a', 1000, 2], ['a', 2500, 3], ['b', 2500, 20]]);
    await assert.rejects(new f.Scheduler().runOnce(), RangeError);
});

test('Scheduler.run stops on abort, also in a long sleep', async () => {
    const s = new f.Scheduler();
    const ac = new AbortController();
    let calls = 0;
    s.add(mock([1]), 3600, () => { calls++; setTimeout(() => ac.abort(), 20); });
    const t0 = Date.now();
    await s.run({ signal: ac.signal });
    assert.equal(calls, 1);
    assert.ok(Date.now() - t0 < 2000);
});
