//! Error codes and stale detection. See `specs/errors.md`.

use crate::model::{ticks_diff, Reading};

/// Why a reading has no value.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum ErrorCode {
    /// No valid value yet.
    NotReady,
    /// The device did not answer in time.
    Timeout,
    /// Transfer or data integrity failure.
    Bus,
    /// Value outside the measurable range.
    Range,
    /// The operation does not exist on this device.
    NotSupported,
}

/// A wrong argument to a constructor or to a method that sets something up.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ConfigError(pub &'static str);

impl core::fmt::Display for ConfigError {
    fn fmt(&self, f: &mut core::fmt::Formatter<'_>) -> core::fmt::Result {
        f.write_str(self.0)
    }
}

impl core::error::Error for ConfigError {}

pub(crate) fn require(condition: bool, message: &'static str) -> Result<(), ConfigError> {
    if condition {
        Ok(())
    } else {
        Err(ConfigError(message))
    }
}

/// True if `reading` is older than `stale_after_s` seconds at `now_ms`.
pub fn is_stale<V>(reading: &Reading<V>, now_ms: u32, stale_after_s: f64) -> bool {
    f64::from(ticks_diff(now_ms, reading.t_ms)) > stale_after_s * 1000.0
}
