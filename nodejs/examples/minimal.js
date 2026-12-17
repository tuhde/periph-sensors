'use strict';
// Smooth a temperature reading once per period. Needs no hardware.
// MockSource stands in for a real sensor; complete.js and demo.js show the periph adapters.

const { Ema, MockSource, Poller, Quantity, celsius, kelvin } = require('../src');

async function main() {
    const values = [21.0, 21.4, 20.8, 25.0, 21.1].map(kelvin);
    const src = new MockSource(Quantity.TEMPERATURE, values);  // Create mock source, (quantity, values, channel='')
    const temp = new Ema(0.2).filter(src);                     // Wrap source in an EMA, (source) → ScalarSource
    const poller = new Poller(temp, 0.2);                      // Poll periodically, (source, periodS s, {clock, sleep})

    for (let i = 0; i < values.length; i++) {
        const { value: r } = await poller.next();              // Wait for the next slot and read, () → {value: Reading}
        console.log(`${celsius(r.value).toFixed(2)} °C`);      // Convert for display, (k K) → number °C
    }
}

main();
