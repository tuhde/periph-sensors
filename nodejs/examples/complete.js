'use strict';
// Tour of an adapter source: channels, readings, filters, errors. Needs no hardware.
//
// StandInDriver answers like periph's INA219 driver and is wrapped directly. With a chip
// attached, let the source construct the driver on a periph connection instead:
//   const src = await Ina219Source.create(connection, { driverArgs: [0.1] });

const { Ema, Poller, Quality, Quantity } = require('../src');
const { Ina219Source } = require('../src/adapters/power');

class StandInDriver {
    constructor() { this.unplugged = false; }

    async voltage() {
        if (this.unplugged) throw new Error('I2C NACK');
        return 12.04;
    }

    async shuntVoltage() { return 0.0512; }
    async current() { return 0.512; }
    async power() { return 6.16; }
}

async function main() {
    const driver = new StandInDriver();
    const src = new Ina219Source(driver);                      // Wrap a driver, (driver, {clock}) → Sensor
    // Ina219Source.create(connection) imports and constructs INA219Minimal instead.

    const pairs = src.quantities();                            // List what read() delivers, () → [quantity, channel][]
    // The order is fixed and is also the order of the readings.
    console.log(pairs);

    const interval = src.minInterval();                        // Get the shortest measurement interval, () → number s
    // 0 means unrestricted: every read() measures.
    console.log('min interval', interval);

    const ready = src.isReady();                               // Check whether read() would wait, () → boolean
    // The periph adapters measure inside read(), so this is always true.
    console.log('ready', ready);

    await src.trigger();                                       // Start a measurement, () → Promise
    // A no-op for these sources; present so that all sources share one interface.

    for (const r of await src.read()) {                        // Measure all channels, () → Promise<Reading[]>
        // All readings of one measurement share tMs and are in SI units.
        console.log(r.quantity, JSON.stringify(r.channel), r.value, r.tMs);
    }

    const shunt = src.channel(Quantity.VOLTAGE, 'shunt');      // Select one value, (quantity, channel='') → ScalarSource
    // Throws a RangeError if the source does not provide the pair.
    console.log('shunt voltage', (await shunt.read()).value, 'V');

    const current = new Ema(0.2).filter(src.channel(Quantity.CURRENT)); // Smooth one channel, (source) → ScalarSource
    // A filtered channel is itself a ScalarSource.
    const poller = new Poller(current, 0.1);                   // Poll periodically, (source, periodS s, {clock, sleep})
    // Slot 0 is acquired at once, later slots every periodS without drift.
    let n = 0;
    for await (const r of poller) {                            // Wait for each slot and read, → Reading
        // The iterator never ends by itself; leave the loop to stop polling.
        console.log(`current ${r.value.toFixed(3)} A`);
        if (++n === 3) break;
    }

    driver.unplugged = true;
    const r = await src.channel(Quantity.VOLTAGE).read();      // Read while the chip does not answer, () → Promise<Reading>
    // A driver error does not reject: the reading has quality ERROR and an error code.
    console.log('failed:', r.quality === Quality.ERROR, r.error);

    await src.close();                                         // Release the source, () → Promise
    // The periph connection stays open; it belongs to the caller.
}

main();
