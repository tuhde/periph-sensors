//! [`StuckDetector`]. See `specs/errors.md`.

use crate::errors::{require, ConfigError};
use crate::filters::Window;
use crate::model::{Quality, Quantity, Reading, Real};
use crate::source::ScalarSource;

/// Wraps a [`ScalarSource`] and marks readings `Suspect` while the last `n` non-error values
/// lie within `epsilon` of each other.
pub struct StuckDetector<S, const CAP: usize> {
    source: S,
    w: Window<Real, CAP>,
    epsilon: Real,
    out: Option<Reading>,
}

impl<S: ScalarSource, const CAP: usize> StuckDetector<S, CAP> {
    /// `n` is the number of values that must agree, `2..=CAP`; `epsilon` the largest spread
    /// (max - min) that still counts as stuck, `>= 0`.
    pub fn new(source: S, n: usize, epsilon: Real) -> Result<Self, ConfigError> {
        require(n >= 2, "n must be >= 2")?;
        require(epsilon >= 0.0, "epsilon must be >= 0")?;
        Ok(Self {
            source,
            w: Window::new(n)?,
            epsilon,
            out: None,
        })
    }

    /// The wrapped source.
    pub fn source_mut(&mut self) -> &mut S {
        &mut self.source
    }
}

impl<S: ScalarSource, const CAP: usize> ScalarSource for StuckDetector<S, CAP> {
    fn quantity(&self) -> Quantity {
        self.source.quantity()
    }
    fn channel(&self) -> &'static str {
        self.source.channel()
    }
    fn read(&mut self) -> Reading {
        let mut r = self.source.read();
        if let Some(out) = self.out {
            if out.t_ms == r.t_ms && self.source.min_interval() > 0.0 {
                return out;
            }
        }
        if r.quality != Quality::Error && !r.value.is_nan() {
            self.w.push(r.value);
            if self.w.is_full() {
                let items = self.w.items();
                let lo = items.iter().copied().fold(items[0], Real::min);
                let hi = items.iter().copied().fold(items[0], Real::max);
                if hi - lo <= self.epsilon {
                    r.quality = r.quality.worst(Quality::Suspect);
                }
            }
        }
        self.out = Some(r);
        r
    }
    fn trigger(&mut self) {
        self.source.trigger()
    }
    fn is_ready(&mut self) -> bool {
        self.source.is_ready()
    }
    fn min_interval(&self) -> f64 {
        self.source.min_interval()
    }
    fn close(&mut self) {
        self.source.close()
    }
}
