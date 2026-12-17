//! Full-stage filters, including the rate changers. See `specs/filters.md`.

use crate::errors::{require, ConfigError, ErrorCode};
use crate::filters::{median_of_sorted, sort, Filter, Window};
use crate::model::{ticks_add, ticks_diff, Quality, Quantity, Reading, Real};
use crate::source::ScalarSource;

/// Arithmetic mean of the last `n` samples.
pub struct Mean<const CAP: usize> {
    w: Window<Real, CAP>,
}

impl<const CAP: usize> Mean<CAP> {
    /// `n` is the window size, `1..=CAP`.
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        Ok(Self { w: Window::new(n)? })
    }
}

impl<const CAP: usize> Filter for Mean<CAP> {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        self.w.push(x);
        let items = self.w.items();
        items.iter().sum::<Real>() / items.len() as Real
    }
    fn reset(&mut self) {
        self.w.clear();
    }
}

/// Mean of the last `n` samples without the `k` lowest and `k` highest; the median while the
/// window holds `2k` samples or fewer.
pub struct TrimmedMean<const CAP: usize> {
    w: Window<Real, CAP>,
    k: usize,
}

impl<const CAP: usize> TrimmedMean<CAP> {
    /// `n` is the window size, `1..=CAP`; `k` the number of samples dropped at each end.
    pub fn new(n: usize, k: usize) -> Result<Self, ConfigError> {
        Ok(Self {
            w: Window::new(n)?,
            k,
        })
    }
}

impl<const CAP: usize> Filter for TrimmedMean<CAP> {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        self.w.push(x);
        let mut buf = [0.0; CAP];
        let s = self.w.sorted(&mut buf);
        let c = s.len();
        if c <= self.k.saturating_mul(2) {
            return median_of_sorted(s);
        }
        s[self.k..c - self.k].iter().sum::<Real>() / (c - 2 * self.k) as Real
    }
    fn reset(&mut self) {
        self.w.clear();
    }
}

/// Replaces outliers by the window median and marks them `Suspect`.
pub struct Hampel<const CAP: usize> {
    w: Window<Real, CAP>,
    n_sigma: Real,
    min_sigma: Real,
    suspect: bool,
}

impl<const CAP: usize> Hampel<CAP> {
    /// A Hampel filter over `n` samples with `n_sigma = 3` and `min_sigma = 0`.
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        Self::with(n, 3.0, 0.0)
    }

    /// `n_sigma` is the threshold in estimated standard deviations, `min_sigma` the lower bound
    /// of the estimate (about one step for quantised sensors). Both are `>= 0`.
    pub fn with(n: usize, n_sigma: Real, min_sigma: Real) -> Result<Self, ConfigError> {
        require(
            n_sigma >= 0.0 && min_sigma >= 0.0,
            "n_sigma and min_sigma must be >= 0",
        )?;
        Ok(Self {
            w: Window::new(n)?,
            n_sigma,
            min_sigma,
            suspect: false,
        })
    }
}

fn distance(a: Real, b: Real) -> Real {
    if a < b {
        b - a
    } else {
        a - b
    }
}

impl<const CAP: usize> Filter for Hampel<CAP> {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        self.w.push(x);
        let mut buf = [0.0; CAP];
        let s = self.w.sorted(&mut buf);
        let m = median_of_sorted(s);
        for v in s.iter_mut() {
            *v = distance(*v, m);
        }
        sort(s);
        let sigma = (1.4826 * median_of_sorted(s)).max(self.min_sigma);
        self.suspect = s.len() >= 3 && distance(x, m) > self.n_sigma * sigma;
        if self.suspect {
            m
        } else {
            x
        }
    }
    fn reset(&mut self) {
        self.w.clear();
        self.suspect = false;
    }
    fn suspect(&self) -> bool {
        self.suspect
    }
}

/// Limits how fast the output follows the input.
pub struct RateLimiter {
    max_rate: Real,
    last: Option<(Real, u32)>,
}

impl RateLimiter {
    /// `max_rate` is the largest change of the output per second, `>= 0`.
    pub fn new(max_rate: Real) -> Result<Self, ConfigError> {
        require(max_rate >= 0.0, "max_rate must be >= 0")?;
        Ok(Self {
            max_rate,
            last: None,
        })
    }
}

impl Filter for RateLimiter {
    fn step(&mut self, x: Real, t_ms: u32) -> Real {
        let y = match self.last {
            None => x,
            Some((y, t)) => {
                let limit = self.max_rate * ticks_diff(t_ms, t).max(0) as Real / 1000.0;
                let mut d = x - y;
                if d > limit {
                    d = limit;
                }
                if d < -limit {
                    d = -limit;
                }
                y + d
            }
        };
        self.last = Some((y, t_ms));
        y
    }
    fn reset(&mut self) {
        self.last = None;
    }
}

/// Holds the output until the input differs from it by more than `width`.
pub struct Deadband {
    width: Real,
    y: Option<Real>,
}

impl Deadband {
    /// `width` is `>= 0`.
    pub fn new(width: Real) -> Result<Self, ConfigError> {
        require(width >= 0.0, "width must be >= 0")?;
        Ok(Self { width, y: None })
    }
}

impl Filter for Deadband {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        // Negated on purpose: a NaN distance holds the output.
        #[allow(clippy::neg_cmp_op_on_partial_ord)]
        let y = match self.y {
            Some(y) if !(distance(x, y) > self.width) => y,
            _ => x,
        };
        self.y = Some(y);
        y
    }
    fn reset(&mut self) {
        self.y = None;
    }
}

/// Two-level switch: 1 at or above `high`, 0 at or below `low`, unchanged in between.
pub struct Hysteresis {
    low: Real,
    high: Real,
    on: Option<bool>,
}

impl Hysteresis {
    /// Requires `low <= high`.
    pub fn new(low: Real, high: Real) -> Result<Self, ConfigError> {
        require(low <= high, "low must be <= high")?;
        Ok(Self {
            low,
            high,
            on: None,
        })
    }
}

impl Filter for Hysteresis {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        let on = if x >= self.high {
            true
        } else if x <= self.low {
            false
        } else {
            self.on.unwrap_or(false)
        };
        self.on = Some(on);
        if on {
            1.0
        } else {
            0.0
        }
    }
    fn reset(&mut self) {
        self.on = None;
    }
}

/// Running statistics (Welford). The output is the input.
///
/// To read the statistics of a filtered source, apply `&mut stats`, or use
/// [`Filtered::filter_ref`](crate::filters::Filtered::filter_ref).
#[derive(Default)]
pub struct Stats {
    count: u32,
    origin: Real,
    mean: Real, // relative to origin
    m2: Real,
    min: Real,
    max: Real,
}

impl Stats {
    /// Empty statistics.
    pub fn new() -> Self {
        Self::default()
    }
    /// Number of samples.
    pub fn count(&self) -> u32 {
        self.count
    }
    /// Mean of the samples; 0 before the first one.
    pub fn mean(&self) -> Real {
        self.origin + self.mean
    }
    /// Sample variance (n - 1); 0 for fewer than 2 samples.
    pub fn variance(&self) -> Real {
        if self.count > 1 {
            self.m2 / (self.count - 1) as Real
        } else {
            0.0
        }
    }
    /// Smallest sample; NaN before the first one.
    pub fn min(&self) -> Real {
        if self.count > 0 {
            self.min
        } else {
            Real::NAN
        }
    }
    /// Largest sample; NaN before the first one.
    pub fn max(&self) -> Real {
        if self.count > 0 {
            self.max
        } else {
            Real::NAN
        }
    }
}

impl Filter for Stats {
    fn step(&mut self, x: Real, _t_ms: u32) -> Real {
        // Accumulated relative to the first sample: in float32 the variance of values with a
        // large offset (pressure in Pa) would otherwise drown in rounding.
        if self.count == 0 {
            self.origin = x;
            self.min = x;
            self.max = x;
        }
        self.count += 1;
        let v = x - self.origin;
        let d = v - self.mean;
        self.mean += d / self.count as Real;
        self.m2 += d * (v - self.mean);
        self.min = self.min.min(x);
        self.max = self.max.max(x);
        x
    }
    fn reset(&mut self) {
        *self = Self::default();
    }
}

/// Least-squares slope, per second, of the last `n` samples.
pub struct Trend<const CAP: usize> {
    w: Window<(u32, Real), CAP>,
}

impl<const CAP: usize> Trend<CAP> {
    /// `n` is the window size, `1..=CAP`.
    pub fn new(n: usize) -> Result<Self, ConfigError> {
        Ok(Self { w: Window::new(n)? })
    }
}

impl<const CAP: usize> Filter for Trend<CAP> {
    fn step(&mut self, x: Real, t_ms: u32) -> Real {
        self.w.push((t_ms, x));
        let items = self.w.items();
        if items.len() < 2 {
            return 0.0;
        }
        let oldest = self.w.oldest().0;
        let seconds = |t: u32| ticks_diff(t, oldest) as Real / 1000.0;
        let c = items.len() as Real;
        let (mut mt, mut mx) = (0.0, 0.0);
        for &(t, v) in items {
            mt += seconds(t);
            mx += v;
        }
        mt /= c;
        mx /= c;
        let (mut num, mut den) = (0.0, 0.0);
        for &(t, v) in items {
            let dt = seconds(t) - mt;
            num += dt * (v - mx);
            den += dt * dt;
        }
        if den != 0.0 {
            num / den
        } else {
            0.0
        }
    }
    fn reset(&mut self) {
        self.w.clear();
    }
}

/// One output of a [`RateChanger`].
#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Sample {
    /// Time of the output.
    pub t_ms: u32,
    /// Value of the output.
    pub x: Real,
    /// Worst quality of the samples it was computed from.
    pub quality: Quality,
}

/// A filter that emits zero or more samples per input. Outputs are computed on demand, so a
/// long gap between two inputs needs no buffer.
pub trait RateChanger {
    /// Consume one sample that is not NaN. Called by [`RateChanger::update_with`].
    fn feed(&mut self, sample: Sample);

    /// Take the oldest pending output.
    fn next_output(&mut self) -> Option<Sample>;

    /// Return to the initial state.
    fn reset(&mut self);

    /// Consume one sample of the given quality and return the outputs it completes. NaN is
    /// ignored. Outputs that are not taken from the iterator stay pending.
    fn update_with(&mut self, x: Real, t_ms: u32, quality: Quality) -> Outputs<'_, Self> {
        if !x.is_nan() {
            self.feed(Sample { t_ms, x, quality });
        }
        Outputs(self)
    }

    /// [`RateChanger::update_with`] for a sample with quality `Ok`.
    fn update(&mut self, x: Real, t_ms: u32) -> Outputs<'_, Self> {
        self.update_with(x, t_ms, Quality::Ok)
    }

    /// Wrap a [`ScalarSource`]; the result is again a `ScalarSource`.
    fn filter<S: ScalarSource>(self, source: S) -> RateChanged<Self, S>
    where
        Self: Sized,
    {
        RateChanged {
            filter: self,
            source,
            out: None,
            consumed: None,
        }
    }
}

impl<F: RateChanger + ?Sized> RateChanger for &mut F {
    fn feed(&mut self, sample: Sample) {
        (**self).feed(sample)
    }
    fn next_output(&mut self) -> Option<Sample> {
        (**self).next_output()
    }
    fn reset(&mut self) {
        (**self).reset()
    }
}

/// Iterator over the pending outputs of a [`RateChanger`].
pub struct Outputs<'a, F: ?Sized>(&'a mut F);

impl<F: RateChanger + ?Sized> Iterator for Outputs<'_, F> {
    type Item = Sample;
    fn next(&mut self) -> Option<Sample> {
        self.0.next_output()
    }
}

/// A [`ScalarSource`] with a [`RateChanger`] applied.
pub struct RateChanged<F, S> {
    filter: F,
    source: S,
    out: Option<Reading>,
    /// `t_ms` of the last reading taken from the source.
    consumed: Option<u32>,
}

impl<F: RateChanger, S: ScalarSource> ScalarSource for RateChanged<F, S> {
    fn quantity(&self) -> Quantity {
        self.source.quantity()
    }
    fn channel(&self) -> &'static str {
        self.source.channel()
    }
    fn read(&mut self) -> Reading {
        let sample = match self.filter.next_output() {
            Some(s) => s,
            None => {
                let r = self.source.read();
                if let Some(out) = self.out {
                    if self.consumed == Some(r.t_ms) && self.source.min_interval() > 0.0 {
                        return out;
                    }
                }
                self.consumed = Some(r.t_ms);
                if r.quality == Quality::Error {
                    self.out = Some(r);
                    return r;
                }
                match self.filter.update_with(r.value, r.t_ms, r.quality).next() {
                    Some(s) => s,
                    None => {
                        let out = Reading::<Real>::failure(
                            r.quantity,
                            r.channel,
                            r.t_ms,
                            ErrorCode::NotReady,
                        );
                        self.out = Some(out);
                        return out;
                    }
                }
            }
        };
        let out = Reading {
            quality: sample.quality,
            ..Reading::new(
                sample.x,
                self.source.quantity(),
                self.source.channel(),
                sample.t_ms,
            )
        };
        self.out = Some(out);
        out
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

/// Emits the mean of every `m` samples, stamped with the time of the newest.
pub struct Decimate {
    m: u32,
    sum: Real,
    count: u32,
    quality: Quality,
    ready: Option<Sample>,
}

impl Decimate {
    /// `m` is `>= 1`.
    pub fn new(m: u32) -> Result<Self, ConfigError> {
        require(m >= 1, "m must be >= 1")?;
        Ok(Self {
            m,
            sum: 0.0,
            count: 0,
            quality: Quality::Ok,
            ready: None,
        })
    }
}

impl RateChanger for Decimate {
    fn feed(&mut self, s: Sample) {
        self.sum += s.x;
        self.count += 1;
        self.quality = self.quality.worst(s.quality);
        if self.count == self.m {
            self.ready = Some(Sample {
                t_ms: s.t_ms,
                x: self.sum / self.m as Real,
                quality: self.quality,
            });
            self.sum = 0.0;
            self.count = 0;
            self.quality = Quality::Ok;
        }
    }
    fn next_output(&mut self) -> Option<Sample> {
        self.ready.take()
    }
    fn reset(&mut self) {
        self.sum = 0.0;
        self.count = 0;
        self.quality = Quality::Ok;
        self.ready = None;
    }
}

enum ResampleState {
    Empty,
    /// One sample seen; `emit` until it has been output.
    First {
        s: Sample,
        emit: bool,
    },
    Running {
        prev: Sample,
        cur: Sample,
        emit: Option<Sample>,
    },
}

/// Linear interpolation onto a fixed grid that starts at the first sample.
pub struct Resample {
    period: i32,
    due: u32,
    state: ResampleState,
}

impl Resample {
    /// `period_ms` is `>= 1`.
    pub fn new(period_ms: i32) -> Result<Self, ConfigError> {
        require(period_ms >= 1, "period_ms must be >= 1")?;
        Ok(Self {
            period: period_ms,
            due: 0,
            state: ResampleState::Empty,
        })
    }
}

impl RateChanger for Resample {
    fn feed(&mut self, s: Sample) {
        self.state = match self.state {
            ResampleState::Empty => {
                self.due = ticks_add(s.t_ms, self.period);
                ResampleState::First { s, emit: true }
            }
            ResampleState::First { s: first, emit } => ResampleState::Running {
                prev: first,
                cur: s,
                emit: emit.then_some(first),
            },
            ResampleState::Running { cur, emit, .. } => ResampleState::Running {
                prev: cur,
                cur: s,
                emit,
            },
        };
    }

    fn next_output(&mut self) -> Option<Sample> {
        match &mut self.state {
            ResampleState::Empty => None,
            ResampleState::First { s, emit } => core::mem::take(emit).then_some(*s),
            ResampleState::Running { prev, cur, emit } => {
                if let Some(first) = emit.take() {
                    return Some(first);
                }
                if ticks_diff(self.due, cur.t_ms) > 0 {
                    return None;
                }
                let span = ticks_diff(cur.t_ms, prev.t_ms);
                let x = if span == 0 {
                    cur.x
                } else {
                    prev.x
                        + (cur.x - prev.x) * ticks_diff(self.due, prev.t_ms) as Real / span as Real
                };
                let out = Sample {
                    t_ms: self.due,
                    x,
                    quality: prev.quality.worst(cur.quality),
                };
                self.due = ticks_add(self.due, self.period);
                Some(out)
            }
        }
    }

    fn reset(&mut self) {
        self.state = ResampleState::Empty;
    }
}
