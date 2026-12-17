//! Smooth a temperature reading once per period. Needs no hardware and no periph:
//! `MockSource` stands in for a real sensor. `complete.rs` and `demo.rs` show the periph adapters.
//!
//!     cargo run --example minimal --features std

use periph_sensors::{
    celsius, kelvin, Ema, Filter, MockSource, Poller, Quantity, StdClock, StdSleep,
};

fn main() {
    let values = [21.0, 21.4, 20.8, 25.0, 21.1].map(|c| Ok(kelvin(c)));
    let src = MockSource::new(Quantity::Temperature, &values); // Create mock source, (quantity, values)
    let ema = Ema::new(0.2).unwrap(); //                          Create the filter, (alpha)
    let temp = ema.filter(src); //                                Wrap the source, (source) → ScalarSource
    let poller = Poller::new(temp, 0.2, StdClock, StdSleep).unwrap(); // Poll periodically, (source, period_s s, clock, sleep)

    for reading in poller.take(5) {
        println!("{:.2} °C", celsius(reading.value)); //          Convert for display, (k K) → °C
    }
}
