//! Filter trait and the Minimal-stage filters, [`Ema`] and [`Median`]. See `specs/filters.md`.

use crate::errors::{require, ConfigError};
use crate::model::{Quality, Quantity, Reading, Real};
use crate::source::ScalarSource;

/// A filter with one output per sample. It does no I/O.
pub trait Filter {
    /// Consume one sample that is not NaN and return the output. Called by [`Filter::update`].
    fn step(&mut self, x: Real, t_ms: u32) -> Real;

    /// Return to the initial state.
    fn reset(&mut self);

    /// True if the output of the last `update()` must be marked `Suspect`.
    fn suspect(&self) -> bool {
        false
    }

    /// Consume one sample and return the output. NaN returns NaN and leaves the state untouched.
    fn update(&mut self, x: Real, t_ms: u32) -> Real {
        if x.is_nan() {
            x
        } else {
            self.step(x, t_ms)
        }
    }

    /// Wrap a [`ScalarSource`]; the result is again a `ScalarSource`. Both the filter and the
    /// source can be passed by value or as `&mut`.
    fn filter<S: ScalarSource>(self, source: S) -> Filtered<Self, S>
    where
        Self: Sized,
    {
        Filtered {
            filter: self,
            source,
            out: None,
        }
    }
}

impl<F: Filter + ?Sized> Filter for &mut F {
    fn step(&mut self, x: Real, t_ms: u32) -> Real {
        (**self).step(x, t_ms)
    }
    fn reset(&mut self) {
        (**self).reset()
    }
    fn suspect(&self) -> bool {
        (**self).suspect()
    }
}

/// A [`ScalarSource`] with a [`Filter`] applied.
pub struct Filtered<F, S> {
    filter: F,
    source: S,
    /// Previous output, with the `t_ms` of the reading it came from.
    out: Option<Reading>,
}

impl<F, S> Filtered<F, S> {
    /// The filter, for example to read the statistics of a `Stats`.
    pub fn filter_ref(&self) -> &F {
        &self.filter
    }

    /// The wrapped source.
    pub fn source_mut(&mut self) -> &mut S {
        &mut self.source
    }
}

impl<F: Filter, S: ScalarSource> ScalarSource for Filtered<F, S> {
    fn quantity(&self) -> Quantity {
        self.source.quantity()
    }
    fn channel(&self) -> &'static str {
        self.source.channel()
    }
    fn read(&mut self) -> Reading {
        let mut r = self.source.read();
        // A rate-limited source repeats its previous reading until min_interval() has passed,
        // recognisable by its t_ms. That is not a new sample.
        if let Some(out) = self.out {
            if out.t_ms == r.t_ms && self.source.min_interval() > 0.0 {
                return out;
            }
        }
        if r.quality != Quality::Error {
            r.value = self.filter.update(r.value, r.t_ms);
            if self.filter.suspect() && !r.value.is_nan() {
                r.quality = r.quality.worst(Quality::Suspect);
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

/// Insertion sort; windows are small.
pub(crate) fn sort<T: Copy + PartialOrd>(a: &mut [T]) {
    for i in 1..a.len() {
        let v = a[i];
        let mut j = i;
        while j > 0 && v < a[j - 1] {
            a[j] = a[j - 1];
            j -= 1;
        }
        a[j] = v;
    }
}

/// Median of a sorted, non-empty slice.
pub(crate) fn median_of_sorted(a: &[Real]) -> Real {
    let n = a.len();
    if n % 2 == 1 {
        a[n / 2]
    } else {
        (a[n / 2 - 1] + a[n / 2]) / 2.0
    }
}

/// Ring buffer of the last `n <= CAP` samples.
pub(crate) struct Window<T, const CAP: usize> {
    ring: [T; CAP],
    n: usize,
    pos: usize,
    count: usize,
}

impl<T: Copy + Default, const CAP: usize> Window<T, CAP> {
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        require(n >= 1 && n <= CAP, "window size must be in 1..=CAP")?;
        Ok(Self {
            ring: [T::default(); CAP],
            n,
            pos: 0,
            count: 0,
        })
    }

    pub fn push(&mut self, x: T) {
        self.ring[self.pos] = x;
        self.pos = (self.pos + 1) % self.n;
        self.count = (self.count + 1).min(self.n);
    }

    pub fn clear(&mut self) {
        self.pos = 0;
        self.count = 0;
    }

    #[cfg(feature = "full")]
    pub fn is_full(&self) -> bool {
        self.count == self.n
    }

    /// The stored samples, in no particular order.
    pub fn items(&self) -> &[T] {
        &self.ring[..self.count]
    }

    /// The oldest sample. The window must not be empty.
    #[cfg(feature = "full")]
    pub fn oldest(&self) -> T {
        self.ring[if self.is_full() { self.pos } else { 0 }]
    }
}

impl<T: Copy + Default + PartialOrd, const CAP: usize> Window<T, CAP> {
    /// The stored samples, sorted into `out`.
    pub fn sorted<'a>(&self, out: &'a mut [T; CAP]) -> &'a mut [T] {
        let s = &mut out[..self.count];
        s.copy_from_slice(self.items());
        sort(s);
        s
    }
}

/// Exponential moving average: `y0 = x0`, then `y = y + alpha * (x - y)`.
pub struct Ema {
    alpha: Real,
    y: Option<Real>,
}

impl Ema {
    /// `alpha` is the smoothing factor, `0 < alpha <= 1`.
    pub fn new(alpha: Real) -> Result<Self, ConfigError> {
        require(alpha > 0.0 && alpha <= 1.0, "alpha must be in (0, 1]")?;
        Ok(Self { alpha, y: None })
    }
}

impl Filter for Ema {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        let y = match self.y {
            Some(y) => y + self.alpha * (x - y),
            None => x,
        };
        self.y = Some(y);
        y
    }
    fn reset(&mut self) {
        self.y = None;
    }
}

/// Median of the last `n` samples (of the samples available while fewer have arrived).
/// `CAP` is the largest window; its storage is part of the value.
pub struct Median<const CAP: usize> {
    w: Window<Real, CAP>,
}

impl<const CAP: usize> Median<CAP> {
    /// `n` is the window size, `1..=CAP`.
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        Ok(Self { w: Window::new(n)? })
    }
}

impl<const CAP: usize> Filter for Median<CAP> {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        self.w.push(x);
        median_of_sorted(self.w.sorted(&mut [0.0; CAP]))
    }
    fn reset(&mut self) {
        self.w.clear();
    }
}
