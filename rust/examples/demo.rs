//! Three redundant temperature sensors, one of which fails. Needs no hardware: `StandInBus`
//! answers like the chips and periph's real drivers talk to it. LM75B, TMP102 and STDS75 are
//! interchangeable here: the chip of the third sensor is swapped by changing the line marked
//! below. With chips attached, pass your HAL's I2C bus instead.
//!
//!     cargo run --example demo --features periph,std

use std::cell::{Cell, RefCell};
use std::rc::Rc;

use embedded_hal::i2c::{ErrorKind, ErrorType, I2c, Operation};
use periph_sensors::adapters::temperature::{Lm75bSource, Stds75Source, Tmp102Source};
use periph_sensors::{
    celsius, Clock, ErrorCode, Poller, Quality, Quantity, RedundantSensor, SensorCell, Sleep,
};

type Third<I2C, C> = Stds75Source<I2C, C>; // or Lm75bSource, or Tmp102Source

struct StandInBus {
    raw: u16,
    /// Reads until the chip stops answering; `None` = never.
    left: Option<u32>,
}

impl ErrorType for StandInBus {
    type Error = ErrorKind;
}

impl I2c for StandInBus {
    fn transaction(&mut self, _: u8, ops: &mut [Operation<'_>]) -> Result<(), ErrorKind> {
        for op in ops {
            if let Operation::Read(out) = op {
                match &mut self.left {
                    Some(0) => return Err(ErrorKind::Other),
                    Some(n) => *n -= 1,
                    None => {}
                }
                out.copy_from_slice(&self.raw.to_be_bytes()[..out.len()]);
            }
        }
        Ok(())
    }
}

// The clock advances only when the poller sleeps, so the demo does not have to wait.
#[derive(Clone, Default)]
struct DemoTime(Rc<Cell<u32>>);

impl Clock for DemoTime {
    fn now_ms(&self) -> u32 {
        self.0.get()
    }
}

impl Sleep for DemoTime {
    fn sleep_ms(&mut self, ms: u32) {
        self.0.set(self.0.get().wrapping_add(ms));
    }
}

fn main() {
    let time = DemoTime::default();
    let bus = |raw, left| StandInBus { raw, left };

    // --- Three sources, one quantity --------------------------------------------------------
    // Different chips with different drivers all deliver Temperature in kelvin, so they can
    // be fused directly. The third one stops answering after four measurements.
    let s1 = RefCell::new(Lm75bSource::new(bus(0x1540, None), 0x48, time.clone()).unwrap()); //  Create an LM75B source, (i2c, addr, clock)
    let s2 = RefCell::new(Tmp102Source::new(bus(0x15A0, None), 0x49, time.clone()).unwrap()); // Create a TMP102 source, (i2c, addr, clock)
    let s3 = RefCell::new(Third::new(bus(0x1560, Some(4)), 0x4A, time.clone()).unwrap()); //     Create the third source, (i2c, addr, clock)

    let mut t1 = s1.channel(Quantity::Temperature, "").unwrap(); // Select each temperature, (quantity, channel) → ScalarSource
    let mut t2 = s2.channel(Quantity::Temperature, "").unwrap();
    let mut t3 = s3.channel(Quantity::Temperature, "").unwrap();
    let inputs: [&mut dyn periph_sensors::ScalarSource; 3] = [&mut t1, &mut t2, &mut t3];

    let room = RedundantSensor::new(inputs, time.clone()) //       Fuse the channels, (sources, clock) → ScalarSource
        .unwrap()
        .max_deviation(1.0) //                                    Flag sources off the median, (K)
        .unwrap()
        .fail_after(3) //                                         Exclude a source, (failed reads in a row)
        .unwrap();

    // --- Watch the failure ------------------------------------------------------------------
    // The fused value stays available throughout. The third source turns Suspect on its first
    // failed read and Excluded on the third in a row; health() says which one needs attention.
    let mut poller = Poller::new(room, 1.0, time.clone(), time).unwrap(); // Poll each second, (source, period_s s, clock, sleep)
    for cycle in 1..=8 {
        let r = poller.next().unwrap(); //                        Fuse one measurement, () → Reading
        if r.quality == Quality::Error {
            print!("{cycle} {:?}", r.error.unwrap_or(ErrorCode::Bus));
        } else {
            print!("{cycle} {:.2} °C", celsius(r.value)); //      Convert for display, (k K) → °C
        }
        for health in poller.source_mut().health() {
            //           Get per-source health, () → [SourceHealth; N]
            print!("  {:?}", health.state);
        }
        println!();
    }
}
