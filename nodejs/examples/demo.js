'use strict';
// Three redundant temperature sensors, one of which fails. Needs no hardware.
//
// StandInDriver answers like the BME280, SHT31 and AHT20 drivers, so the chip of the third
// sensor can be swapped by changing the lines marked below. With chips attached, construct
// each source with `await <Source>.create(connection)` instead.

const { Poller, Quality, Quantity, RedundantSensor, celsius } = require('../src/full');
const environmental = require('../src/adapters/environmental');
const humidity = require('../src/adapters/humidity');

const THIRD = environmental.Aht20Source; // or environmental.Bme280Source, or humidity.Sht31Source

class StandInDriver {
    constructor(temperatureC, failsAfter = Infinity) {
        this._t = temperatureC;
        this._left = failsAfter;
    }

    async temperature() {                  // BME280
        if (this._left === 0) throw new Error('I2C NACK');
        this._left--;
        return this._t;
    }

    async humidity() { return 45.0; }      // BME280
    async pressure() { return 1013.25; }   // BME280, hPa

    async read() {
        const t = await this.temperature();
        // SHT31's read() resolves to an array and AHT20's to an object; this is both.
        return { 0: t, 1: 45.0, temperature_c: t, humidity_pct: 45.0 };
    }
}

async function main() {
    // --- Three sources, one quantity ----------------------------------------------------
    // Different chips with different driver APIs and units all deliver TEMPERATURE in kelvin,
    // so they can be fused directly. The third one stops answering after four measurements.
    // The clock advances one second per cycle, so that the AHT20's 1 s minimum interval
    // passes without the demo having to wait for it.
    let now = 0;
    const clock = () => now;
    const sleep = async (ms) => { now += ms; };

    const sources = [
        new environmental.Bme280Source(new StandInDriver(21.3), { clock }),  // Wrap a BME280 driver, (driver, {clock})
        new humidity.Sht31Source(new StandInDriver(21.6), { clock }),        // Wrap an SHT31 driver, (driver, {clock})
        new THIRD(new StandInDriver(21.4, 4), { clock }),                    // Wrap the third driver, (driver, {clock})
    ];
    const room = new RedundantSensor(                              // Fuse the channels, (sources, options) → ScalarSource
        sources.map((s) => s.channel(Quantity.TEMPERATURE)),       // Select each temperature, (quantity) → ScalarSource
        { strategy: 'median', maxDeviation: 1.0, failAfter: 3, clock });

    // --- Watch the failure --------------------------------------------------------------
    // The fused value stays available throughout. The third source turns SUSPECT on its first
    // failed read and EXCLUDED on the third in a row; health() says which one needs attention.
    const poller = new Poller(room, 1, { clock, sleep });          // Poll each second, (source, periodS s, {clock, sleep})
    for (let cycle = 1; cycle <= 8; cycle++) {
        const { value: r } = await poller.next();                  // Fuse one measurement, () → {value: Reading}
        const states = room.health().map((h) => h.state);          // Get per-source health, () → object[]
        if (r.quality === Quality.ERROR) console.log(cycle, r.error, states.join(' '));
        else console.log(cycle, `${celsius(r.value).toFixed(2)} °C`, states.join(' ')); // Convert for display, (k K) → number °C
    }
}

main();
