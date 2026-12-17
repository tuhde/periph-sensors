'use strict';
// Every chip source on a stub driver, and against the real periph drivers if periph is installed.

const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { ErrorCode, Quality, Quantity: Q } = require('../src');
const { ImageSource, Vector3Source } = require('../src/full');

const dir = path.join(__dirname, '../src/adapters');
const categories = fs.readdirSync(dir)
    .filter((n) => n.endsWith('.js') && !n.startsWith('_'))
    .map((n) => n.slice(0, -3));
const sources = categories.flatMap((category) =>
    Object.entries(require(`../src/adapters/${category}`)).map(([name, Source]) => ({ category, name, Source })));

const clock = () => 0;

/** A driver on which `method` resolves to results[method], and every other method to `fallback`. */
function stub(results, fallback) {
    return new Proxy({}, {
        get: (_, name) => (typeof name !== 'string' || name === 'then' || name.startsWith('_')
            ? undefined
            : async (...args) => {
                const r = name in results ? results[name] : fallback;
                return typeof r === 'function' ? r(...args) : r;
            }),
    });
}

/** A driver result that satisfies every output of every call of a source class. */
function okResults(Source) {
    const results = { status: 0, rangeValid: true, readFrame: new Array(768).fill(25), activeEnergy: 1 };
    for (const { method, outputs } of Source.calls) {
        for (const [key, q] of outputs) {
            const v = [Q.ACCELERATION, Q.ANGULAR_RATE, Q.MAGNETIC_FLUX].includes(q) ? [1, 2, 3] : 2;
            if (key === null) results[method] = v;
            else (results[method] ??= { warmed_up: true })[key] = v;
        }
    }
    return results;
}

test('all categories and chips are present', () => {
    assert.equal(categories.length, 12);
    assert.equal(sources.length, 97);
});

for (const { category, name, Source } of sources) {
    test(`${category}/${name}: stub driver`, async () => {
        const good = new Source(stub(okResults(Source), 2), { clock });
        const readings = await good.read();
        assert.deepEqual(readings.map((r) => [r.quantity, r.channel]), good.quantities());
        assert.ok(readings.length > 0);
        for (const r of readings) assert.equal(r.error, null);

        const boom = () => { throw new Error('nack'); };
        const bad = new Source(stub({ status: 0 }, boom), { clock });
        const failed = await bad.read();
        assert.deepEqual(failed.map((r) => r.error), bad.quantities().map(() => ErrorCode.BUS));
    });
}

const get = (category, name) => require(`../src/adapters/${category}`)[name];
const read = (Source, results, options = { clock }) => new Source(stub(results), options).read();
const near = (a, b) => assert.ok(Math.abs(a - b) <= 1e-9 * Math.max(1, Math.abs(b)), `${a} != ${b}`);

test('conversions to SI', async () => {
    let r = await read(get('environmental', 'Bme280Source'), { temperature: 20, humidity: 50, pressure: 1013 });
    near(r[0].value, 293.15);
    near(r[1].value, 0.5);
    near(r[2].value, 101300);
    r = await read(get('accelerometer', 'Lis3dhSource'), { read: { x: 1, y: 0, z: -1 } });
    assert.deepEqual(r[0].value, [9.80665, 0, -9.80665]);
    r = await read(get('gyroscope', 'Itg3200Source'), { readGyro: [180, 0, 0] });
    near(r[0].value[0], Math.PI);
    r = await read(get('magnetometer', 'Ak8975Source'), { readField: { x: 48, y: 0, z: 0 } });
    near(r[0].value[0], 48e-6);
    r = await read(get('tof', 'Vl6180xSource'), { readRange: 42 });
    near(r[0].value, 0.042);
    r = await read(get('gas', 'Rrh62000Source'), { read: {
        pm1_ug_m3: 1, pm2_5_ug_m3: 2, pm10_ug_m3: 3, tvoc: 100, eco2_ppm: 400, temperature_c: 20, humidity_rh: 40,
    } });
    near(r[1].value, 2e-9);
    near(r[3].value, 100e-9);
    near(r[4].value, 400e-6);
});

test('result shapes that differ between drivers', async () => {
    let r = await read(get('humidity', 'Dht11Source'), { read: { temperature: 21, humidity: 40 } });
    near(r[0].value, 294.15);
    near(r[1].value, 0.4);
    r = await read(get('temperature', 'Mlx90632Source'), { read: { objectC: 30, ambientC: 20 } });
    assert.deepEqual(r.map((x) => [x.channel, Math.round(x.value * 100) / 100]),
        [['object', 303.15], ['ambient', 293.15]]);
});

test('null and NaN give RANGE', async () => {
    const Hmc = get('magnetometer', 'Hmc5883lSource');
    let r = await read(Hmc, { magneticField: { x: 1e-5, y: null, z: 2e-5 } });
    assert.equal(r[0].error, ErrorCode.RANGE);
    r = await read(get('light', 'Bh1750Source'), { read: NaN });
    assert.equal(r[0].error, ErrorCode.RANGE);
});

test('channel types', () => {
    const imu = new (get('imu', 'Lsm6dslSource'))(stub({}));
    assert.ok(imu.channel(Q.ACCELERATION) instanceof Vector3Source);
    const cam = new (get('temperature', 'Mlx90640Source'))(stub({}));
    const image = cam.channel(Q.TEMPERATURE, 'object');
    assert.ok(image instanceof ImageSource);
    assert.deepEqual([image.width(), image.height()], [32, 24]);
    assert.ok(!(cam.channel(Q.TEMPERATURE, 'ambient') instanceof ImageSource));
});

test('MLX90640: NaN pixels stay NaN', async () => {
    const frame = new Array(768).fill(25);
    frame[5] = NaN;
    const r = await read(get('temperature', 'Mlx90640Source'), { readFrame: frame, readAmbient: 22 });
    assert.equal(r[0].quality, Quality.OK);
    near(r[0].value[0], 298.15);
    assert.ok(Number.isNaN(r[0].value[5]));
    assert.equal(frame[0], 25);
});

test('ENS160 validity', async () => {
    const Ens = get('gas', 'Ens160Source');
    const air = { eco2Ppm: 400, tvocPpb: 10 };
    const statuses = (...s) => () => s.shift();
    let r = await read(Ens, { status: statuses(0, 0), readAirQuality: air });
    assert.deepEqual(r.map((x) => x.quality), [Quality.OK, Quality.OK]);
    r = await read(Ens, { status: statuses(1, 1), readAirQuality: air });
    assert.deepEqual(r.map((x) => x.quality), [Quality.SUSPECT, Quality.SUSPECT]);
    r = await read(Ens, { status: statuses(3) });
    assert.equal(r[0].error, ErrorCode.NOT_READY);
    const invalid = () => { throw new Error('data not valid'); };
    r = await read(Ens, { status: statuses(0, 2), readAirQuality: invalid });
    assert.equal(r[0].error, ErrorCode.NOT_READY);
    r = await read(Ens, { status: statuses(0, 0), readAirQuality: invalid });
    assert.equal(r[0].error, ErrorCode.BUS);
});

test('SGP30 is SUSPECT for the first 15 s', async () => {
    let now = 1000;
    const s = new (get('gas', 'Sgp30Source'))(stub({ read: { co2eq_ppm: 400, tvoc_ppb: 0 } }), { clock: () => now });
    assert.equal((await s.read())[0].quality, Quality.SUSPECT);
    now = 16000;
    assert.equal((await s.read())[0].quality, Quality.OK);
});

test('RRH46410 is SUSPECT until warmed up', async () => {
    const r = await read(get('gas', 'Rrh46410Source'),
        { read: { eco2_ppm: 400, tvoc_mg_m3: 0.1, warmed_up: false } });
    assert.deepEqual(r.map((x) => x.quality), [Quality.SUSPECT, Quality.SUSPECT]);
});

test('ADE7953 accumulates energy', async () => {
    const s = new (get('power', 'Ade7953Source'))(
        stub({ voltage: 230, current: 1, activePower: 230, activeEnergy: 0.5 }), { clock });
    assert.equal((await s.read())[3].value, 1800);
    assert.equal((await s.read())[3].value, 3600);
});

test('ToF: an invalid range gives RANGE', async () => {
    for (const name of ['Vl53l0xSource', 'Vl53l1xSource']) {
        const r = await read(get('tof', name), { distance: 8190, rangeValid: false });
        assert.equal(r[0].error, ErrorCode.RANGE);
    }
});

test('VEML6070 passes rsetKohm to the driver', async () => {
    const r = await read(get('light', 'Veml6070Source'), { readIrradiance: (rset) => rset }, { clock, rsetKohm: 150 });
    assert.equal(r[0].value, 150);
});

test('IMU magnetometer only with an enabled Full driver', () => {
    for (const name of ['Icm20948Source', 'Mpu9250Source', 'Mpu9255Source']) {
        const Source = get('imu', name);
        assert.equal(new Source({}).quantities().length, 2);
        assert.deepEqual(new Source({ _magEnabled: true }).quantities()[2], [Q.MAGNETIC_FLUX, '']);
    }
});

test('a missing driver or connection is rejected', async () => {
    const Source = get('temperature', 'Lm75bSource');
    assert.throws(() => new Source(), TypeError);
    await assert.rejects(Source.create(null), TypeError);
});

// ---- against the real drivers ----

let periph = null;
try {
    periph = require.resolve('periph/package.json');
} catch { /* not installed */ }

if (!periph && process.env.PERIPH_SENSORS_REQUIRE_PERIPH) {
    test('periph is installed', () => assert.fail('periph is required but cannot be resolved'));
}
const skip = periph ? false : 'periph is not installed';

for (const { category, name, Source } of sources) {
    test(`${category}/${name}: methods exist on the periph driver`, { skip }, () => {
        const Driver = require(`periph/src/chips/${Source.path}`)[Source.driverClass];
        assert.equal(typeof Driver, 'function');
        const methods = new Source({}).quantities().length && new Source({})._calls.map((c) => c.method);
        for (const m of [...methods, ...Source.initMethods]) assert.equal(typeof Driver.prototype[m], 'function', m);
    });
}

test('LM75B on the periph mock connection', { skip }, async () => {
    const { I2CConnectionMock } = require('periph/src/connection/i2c_mock');
    const conn = new I2CConnectionMock();
    conn.setRegister(0x00, [0x19, 0x00]);
    const s = await get('temperature', 'Lm75bSource').create(conn);
    near((await s.read())[0].value, 298.15);
    conn.failNextWrites(1);
    assert.equal((await s.read())[0].error, ErrorCode.BUS);
});

test('SHT31 on the periph mock connection', { skip }, async () => {
    const { I2CConnectionMock } = require('periph/src/connection/i2c_mock');
    const { crc8 } = require('periph/src/connection/crc');
    const conn = new I2CConnectionMock();
    const word = [0x66, 0x66];
    const crc = crc8(Buffer.from(word));
    conn.queueRead([...word, crc, ...word, crc]);
    const s = await get('humidity', 'Sht31Source').create(conn);
    const [t, h] = await s.read();
    near(t.value, -45 + 175 * 0x6666 / 65535 + 273.15);
    near(h.value, 0x6666 / 65535);
});

test('INA226 receives its driver arguments', { skip }, async () => {
    const { I2CConnectionMock } = require('periph/src/connection/i2c_mock');
    const s = await get('power', 'Ina226Source').create(new I2CConnectionMock(), { driverArgs: [0.01, 4] });
    assert.equal(s.driver._currentLsb, 4 / 32768);
});

// A connection on which every transfer fails, like a bus without the chip on it.
function deadConnection() {
    return new Proxy({}, {
        get: (_, name) => {
            if (name === 'then' || typeof name !== 'string') return undefined;
            if (name === 'intPin' || name === 'enPin') return null;
            return async () => { throw new Error('I2C NACK (dead bus)'); };
        },
    });
}

test('a dead bus gives a rejection or ERROR readings, never an unhandled rejection', { skip }, async () => {
    const unhandled = [];
    const onUnhandled = (reason) => unhandled.push(String(reason && reason.stack || reason));
    const saved = process.listeners('unhandledRejection');
    process.removeAllListeners('unhandledRejection');
    process.on('unhandledRejection', onUnhandled);
    try {
        const outcomes = await Promise.all(sources.map(async ({ category, name, Source }) => {
            if (name === 'Dht11Source') return null; // pin protocol, no bus connection
            let timer;
            const attempt = (async () => {
                let s;
                try {
                    s = await Source.create(deadConnection(), {
                        driverArgs: name === 'Lsm303Source' || name === 'Veml6070Source' ? [deadConnection()]
                            : name === 'Ade7953Source' ? [1, 1] : [],
                    });
                } catch {
                    return null;
                }
                const readings = await s.read();
                return readings.every((r) => r.quality === Quality.ERROR)
                    ? null : `${category}/${name}: ${JSON.stringify(readings)}`;
            })();
            const hung = new Promise((resolve) => {
                timer = setTimeout(() => resolve(`${category}/${name}: still pending after 30 s`), 30000);
            });
            const out = await Promise.race([attempt, hung]);
            clearTimeout(timer);
            return out;
        }));
        await new Promise((resolve) => setTimeout(resolve, 500));
        assert.deepEqual(outcomes.filter(Boolean), []);
        assert.deepEqual(unhandled, []);
    } finally {
        process.removeListener('unhandledRejection', onUnhandled);
        for (const l of saved) process.on('unhandledRejection', l);
    }
});
