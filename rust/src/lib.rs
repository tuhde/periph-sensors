//! Sensor abstraction, filters and redundancy on top of the
//! [`periph`](https://github.com/tuhde/Periph) chip drivers.
//!
//! `no_std` and without heap allocation: every buffer is part of its object, and window sizes
//! are bounded by const generics.
//!
//! Features:
//!
//! - default: the Minimal stage (model, sources, [`Ema`](filters::Ema),
//!   [`Median`](filters::Median), pollers)
//! - `full`: all other filters, fixed point, vector and image sources, composites, health
//! - `periph`: sources for the periph chip drivers (implies `full`)
//! - `std`: system clock and sleep
//! - `float32`: measured values are `f32` instead of `f64`
//!
//! ```
//! use periph_sensors::{Filter, MockSource, Quantity, ScalarSource};
//! use periph_sensors::filters::Ema;
//!
//! let values = [Ok(280.0), Ok(290.0)];
//! let mut t = Ema::new(0.5).unwrap().filter(MockSource::new(Quantity::Temperature, &values));
//! assert_eq!(t.read().value, 280.0);
//! assert_eq!(t.read().value, 285.0);
//! ```
#![cfg_attr(not(any(feature = "std", test)), no_std)]
#![warn(missing_docs)]

pub mod errors;
pub mod filters;
pub mod model;
pub mod poller;
pub mod source;

#[cfg(feature = "full")]
pub mod composite;
#[cfg(feature = "full")]
pub mod filters_full;
#[cfg(feature = "full")]
pub mod fixed;
#[cfg(feature = "full")]
pub mod health;
#[cfg(feature = "full")]
pub mod source_full;

#[cfg(feature = "periph")]
pub mod adapters;

#[cfg(feature = "full")]
pub use composite::{
    DerivedSensor, HealthState, RedundantSensor, Scheduler, SourceHealth, Strategy,
};
pub use errors::{is_stale, ConfigError, ErrorCode};
pub use filters::{Ema, Filter, Median};
#[cfg(feature = "full")]
pub use health::StuckDetector;
pub use model::{celsius, hectopascal, kelvin, percent, ppb, ppm, ug_per_m3};
pub use model::{ticks_add, ticks_diff, Clock, Quality, Quantity, Reading, Real, Sleep, Value};
#[cfg(feature = "std")]
pub use model::{ticks_ms, StdClock, StdSleep};
pub use poller::{Poller, SensorPoller};
pub use source::{MockSource, ScalarChannel, ScalarSource, Sensor, SensorCell};
