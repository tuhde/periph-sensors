//! Tour of an adapter source: channels, readings, filters, errors. Needs no hardware:
//! `StandInBus` answers like an INA219 and periph's real driver talks to it. With a chip
//! attached, pass your HAL's I2C bus instead.
//!
//!     cargo run --example complete --features periph,std

use std::cell::{Cell, RefCell};
use std::rc::Rc;

use embedded_hal::i2c::{ErrorKind, ErrorType, I2c, Operation};
use periph_sensors::adapters::power::Ina219Source;
use periph_sensors::{
    Ema, Filter, Poller, Quantity, ScalarSource, Sensor, SensorCell, StdClock, StdSleep, Value,
};

#[derive(Clone, Default)]
struct StandInBus {
    unplugged: Rc<Cell<bool>>,
    register: u8,
}

impl ErrorType for StandInBus {
    type Error = ErrorKind;
}

impl I2c for StandInBus {
    fn transaction(&mut self, _: u8, ops: &mut [Operation<'_>]) -> Result<(), ErrorKind> {
        if self.unplugged.get() {
            return Err(ErrorKind::Other);
        }
        for op in ops {
            match op {
                Operation::Write(bytes) => self.register = bytes[0],
                Operation::Read(out) => {
                    let value: u16 = match self.register {
                        1 => 5120,      // shunt voltage, 10 µV steps: 51.2 mV
                        2 => 3010 << 3, // bus voltage, 4 mV steps: 12.04 V
                        3 => 2500,
                        4 => 8389,
                        _ => 0,
                    };
                    out.copy_from_slice(&value.to_be_bytes()[..out.len()]);
                }
            }
        }
        Ok(())
    }
}

fn main() {
    let bus = StandInBus::default();
    let unplugged = bus.unplugged.clone();
    let source = Ina219Source::new(bus, 0x40, 0.1, 2.0, StdClock).unwrap(); // Create driver and source, (i2c, addr, r_shunt Ω, max_current A, clock)
                                                                            // With a driver you already have: Ina219Source::from_driver(driver, clock).

    // The order is fixed and is also the order of the readings.
    for (quantity, channel) in source.quantities() {
        //         Describe the outputs, () → &[(Quantity, &str)]
        println!("output {quantity:?} channel '{channel}'");
    }

    // 0 means unrestricted: every read measures.
    println!("min interval {} s", source.min_interval()); //    Shortest measurement interval, () → s

    // Several channels can read one sensor, so the sensor lives in a RefCell.
    let sensor = RefCell::new(source);

    // All readings of one measurement share t_ms and are in SI units.
    for r in sensor.borrow_mut().read() {
        //                    Measure all channels, () → &[Reading<Value>]
        if let Value::Scalar(v) = r.value {
            println!("{:?} '{}' {v:.4} at {} ms", r.quantity, r.channel, r.t_ms);
        }
    }

    // Fails if the sensor does not provide the pair.
    let mut shunt = sensor.channel(Quantity::Voltage, "shunt").unwrap(); // Select one value, (quantity, channel) → ScalarSource
    println!("shunt voltage {:.4} V", shunt.read().value);

    let amps = sensor.channel(Quantity::Current, "").unwrap();
    // A filtered channel is itself a ScalarSource.
    let smooth = Ema::new(0.2).unwrap().filter(amps); //        Smooth one channel, (source) → ScalarSource
                                                      // Slot 0 is acquired at once, later slots every period_s without drift.
    let poller = Poller::new(smooth, 0.1, StdClock, StdSleep).unwrap(); // Poll periodically, (source, period_s s, clock, sleep)
    for r in poller.take(3) {
        println!("current {:.3} A", r.value);
    }

    unplugged.set(true);
    // A failed measurement is no panic and no Err: the reading carries the error code.
    let bad = sensor.channel(Quantity::Voltage, "").unwrap().read(); // Read from a dead bus, () → Reading
    println!("failed: {:?} {:?}", bad.quality, bad.error);

    // The bus was moved into the driver and is released with the source.
    sensor.borrow_mut().close(); //                             Release the source, ()
}
