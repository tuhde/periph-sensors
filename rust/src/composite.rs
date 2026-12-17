//! Full-stage composites: [`RedundantSensor`], [`DerivedSensor`], [`Scheduler`].
//! See `specs/composite.md`.

use crate::errors::{require, ConfigError, ErrorCode};
use crate::filters::{median_of_sorted, sort};
use crate::model::{ticks_add, ticks_diff, Clock, Quality, Quantity, Reading, Real, Sleep, Value};
use crate::poller::period_ms;
use crate::source::{ScalarSource, Sensor};

fn older(a: u32, b: u32) -> u32 {
    if ticks_diff(b, a) < 0 {
        b
    } else {
        a
    }
}

/// How a [`RedundantSensor`] combines the values of its sources.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Strategy {
    /// Median of the values.
    Median,
    /// Arithmetic mean.
    Mean,
    /// `Σw·x / Σw` with [`RedundantSensor::weights`].
    Weighted,
}

/// State of one input of a [`RedundantSensor`].
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HealthState {
    /// Delivering usable values.
    Ok,
    /// The last reads were bad, but not yet often enough to exclude the source.
    Suspect,
    /// Not used for fusion until it has recovered.
    Excluded,
}

/// Health of one input of a [`RedundantSensor`].
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct SourceHealth {
    /// Current state.
    pub state: HealthState,
    /// Consecutive bad reads.
    pub bad: u32,
    /// Consecutive good reads.
    pub good: u32,
    /// The most recent error the source reported.
    pub last_error: Option<ErrorCode>,
}

#[derive(Clone, Copy, Default)]
struct State {
    bad: u32,
    good: u32,
    last_error: Option<ErrorCode>,
    excluded: bool,
    disagreed: bool,
}

/// Fuses `N` [`ScalarSource`]s of one quantity and excludes the ones that keep failing.
///
/// Sources of different types are passed as `[&mut dyn ScalarSource; N]`. Options are set with
/// the builder methods and default to those of the spec.
pub struct RedundantSensor<S, C, const N: usize> {
    sources: [S; N],
    clock: C,
    quantity: Quantity,
    strategy: Strategy,
    weights: [Real; N],
    max_deviation: Option<Real>,
    fail_after: u32,
    recover_after: u32,
    stale_after: Option<f64>,
    state: [State; N],
}

fn distance(a: Real, b: Real) -> Real {
    if a < b {
        b - a
    } else {
        a - b
    }
}

fn median(values: &mut [Real]) -> Real {
    sort(values);
    median_of_sorted(values)
}

impl<S: ScalarSource, C: Clock, const N: usize> RedundantSensor<S, C, N> {
    /// Median fusion of `sources`. `clock` must be in the domain of the readings' `t_ms`.
    pub fn new(sources: [S; N], clock: C) -> Result<Self, ConfigError> {
        require(N >= 1, "at least one source is required")?;
        let quantity = sources[0].quantity();
        require(
            sources.iter().all(|s| s.quantity() == quantity),
            "all sources must deliver the same quantity",
        )?;
        let equivalent = sources
            .iter()
            .filter(|s| s.channel() == "equivalent")
            .count();
        require(
            quantity != Quantity::Co2 || equivalent == 0 || equivalent == N,
            "equivalent CO2 cannot be mixed with other CO2 channels",
        )?;
        Ok(Self {
            sources,
            clock,
            quantity,
            strategy: Strategy::Median,
            weights: [1.0; N],
            max_deviation: None,
            fail_after: 3,
            recover_after: 3,
            stale_after: None,
            state: [State::default(); N],
        })
    }

    /// Fuse with the arithmetic mean.
    pub fn mean(mut self) -> Self {
        self.strategy = Strategy::Mean;
        self
    }

    /// Fuse with one positive weight per source.
    pub fn weights(mut self, weights: [Real; N]) -> Result<Self, ConfigError> {
        require(
            weights.iter().all(|w| *w > 0.0),
            "weighted needs one positive weight per source",
        )?;
        self.strategy = Strategy::Weighted;
        self.weights = weights;
        Ok(self)
    }

    /// Treat values further than `max_deviation` from the median as outliers.
    pub fn max_deviation(mut self, max_deviation: Real) -> Result<Self, ConfigError> {
        require(max_deviation >= 0.0, "max_deviation must be >= 0")?;
        self.max_deviation = Some(max_deviation);
        Ok(self)
    }

    /// Exclude a source after this many consecutive bad reads (default 3).
    pub fn fail_after(mut self, reads: u32) -> Result<Self, ConfigError> {
        require(reads >= 1, "fail_after must be >= 1")?;
        self.fail_after = reads;
        Ok(self)
    }

    /// Readmit a source after this many consecutive good reads (default 3).
    pub fn recover_after(mut self, reads: u32) -> Result<Self, ConfigError> {
        require(reads >= 1, "recover_after must be >= 1")?;
        self.recover_after = reads;
        Ok(self)
    }

    /// Do not use readings older than `seconds`.
    pub fn stale_after(mut self, seconds: f64) -> Result<Self, ConfigError> {
        require(seconds >= 0.0, "stale_after must be >= 0")?;
        self.stale_after = Some(seconds);
        Ok(self)
    }

    /// The sources, in the order given to [`RedundantSensor::new`].
    pub fn sources_mut(&mut self) -> &mut [S; N] {
        &mut self.sources
    }

    /// Health of each source, in the order given to [`RedundantSensor::new`].
    pub fn health(&self) -> [SourceHealth; N] {
        self.state.map(|s| SourceHealth {
            state: if s.excluded {
                HealthState::Excluded
            } else if s.bad > 0 {
                HealthState::Suspect
            } else {
                HealthState::Ok
            },
            bad: s.bad,
            good: s.good,
            last_error: s.last_error,
        })
    }

    fn is_candidate(&self, r: &Reading, now: u32) -> bool {
        matches!(r.quality, Quality::Ok | Quality::Suspect)
            && r.value.is_finite()
            && self
                .stale_after
                .map_or(true, |s| f64::from(ticks_diff(now, r.t_ms)) <= s * 1000.0)
    }

    fn fuse(&self, readings: &[Reading; N], used: &[bool; N]) -> Real {
        let mut values = [0.0; N];
        let mut n = 0;
        let (mut sum, mut weight) = (0.0, 0.0);
        for i in (0..N).filter(|&i| used[i]) {
            values[n] = readings[i].value;
            n += 1;
            let w = if self.strategy == Strategy::Weighted {
                self.weights[i]
            } else {
                1.0
            };
            sum += w * readings[i].value;
            weight += w;
        }
        if self.strategy == Strategy::Median {
            median(&mut values[..n])
        } else {
            sum / weight
        }
    }

    /// Value to judge excluded sources by while all sources are excluded.
    fn recovery_reference(
        &self,
        readings: &[Reading; N],
        cand: &[bool; N],
        max_deviation: Real,
    ) -> Option<Real> {
        let mut values = [0.0; N];
        let mut n = 0;
        for i in (0..N).filter(|&i| cand[i] && !self.state[i].disagreed) {
            values[n] = readings[i].value;
            n += 1;
        }
        if n > 0 {
            return Some(median(&mut values[..n]));
        }
        for i in (0..N).filter(|&i| cand[i]) {
            values[n] = readings[i].value;
            n += 1;
        }
        if n == 0 {
            return None;
        }
        let m = median(&mut values[..n]);
        let agreeing = values[..n]
            .iter()
            .filter(|v| distance(**v, m) <= max_deviation)
            .count();
        (2 * agreeing > N).then_some(m)
    }
}

impl<S: ScalarSource, C: Clock, const N: usize> ScalarSource for RedundantSensor<S, C, N> {
    fn quantity(&self) -> Quantity {
        self.quantity
    }

    fn read(&mut self) -> Reading {
        let mut readings = [Reading::new(0.0, self.quantity, "", 0); N];
        for (r, s) in readings.iter_mut().zip(self.sources.iter_mut()) {
            *r = s.read();
        }
        let now = self.clock.now_ms();

        let mut cand = [false; N];
        let mut used = [false; N];
        let mut outlier = [false; N];
        let mut values = [0.0; N];
        let mut active = 0;
        for i in 0..N {
            cand[i] = self.is_candidate(&readings[i], now);
            used[i] = cand[i] && !self.state[i].excluded;
            if used[i] {
                values[active] = readings[i].value;
                active += 1;
            }
        }
        if let (Some(max), true) = (self.max_deviation, active >= 3) {
            let m = median(&mut values[..active]);
            for i in 0..N {
                if used[i] && distance(readings[i].value, m) > max {
                    outlier[i] = true;
                    used[i] = false;
                }
            }
        }
        let n_used = used.iter().filter(|u| **u).count();
        let fused = (n_used > 0).then(|| self.fuse(&readings, &used));

        let mut reference = fused;
        let mut trusted_only = false;
        if let Some(max) = self.max_deviation {
            if self.state.iter().all(|s| s.excluded) {
                reference = self.recovery_reference(&readings, &cand, max);
                trusted_only = (0..N).any(|i| cand[i] && !self.state[i].disagreed);
            }
        }

        for i in 0..N {
            let max_deviation = self.max_deviation;
            let s = &mut self.state[i];
            if readings[i].error.is_some() {
                s.last_error = readings[i].error;
            }
            let good = if !s.excluded {
                used[i]
            } else {
                cand[i]
                    && match (max_deviation, reference) {
                        (None, _) => true,
                        (Some(max), Some(r)) => {
                            distance(readings[i].value, r) <= max && !(trusted_only && s.disagreed)
                        }
                        (Some(_), None) => false,
                    }
            };
            if good {
                s.disagreed = false;
                s.bad = 0;
                s.good = s.good.saturating_add(1);
                if s.excluded && s.good >= self.recover_after {
                    s.excluded = false;
                }
            } else {
                if cand[i] && (outlier[i] || (s.excluded && fused.is_some())) {
                    s.disagreed = true;
                }
                s.good = 0;
                s.bad = s.bad.saturating_add(1);
                if s.bad >= self.fail_after {
                    s.excluded = true;
                }
            }
        }

        let Some(value) = fused else {
            return Reading::<Real>::failure(self.quantity, "", now, ErrorCode::NotReady);
        };
        let mut t = None;
        let mut pair = [0.0; 2];
        for (k, i) in (0..N).filter(|&i| used[i]).enumerate() {
            t = Some(t.map_or(readings[i].t_ms, |t| older(t, readings[i].t_ms)));
            if k < 2 {
                pair[k] = readings[i].value;
            }
        }
        let mut out = Reading::new(value, self.quantity, "", t.unwrap_or(now));
        if let Some(max) = self.max_deviation {
            if n_used == 2 && distance(pair[0], pair[1]) > max {
                out.quality = Quality::Suspect;
            }
        }
        out
    }

    fn trigger(&mut self) {
        self.sources.iter_mut().for_each(|s| s.trigger())
    }
    fn is_ready(&mut self) -> bool {
        self.sources.iter_mut().all(|s| s.is_ready())
    }
    /// The slowest input: once it has passed, every input measures again.
    fn min_interval(&self) -> f64 {
        self.sources
            .iter()
            .map(|s| s.min_interval())
            .fold(0.0, f64::max)
    }
    fn close(&mut self) {
        self.sources.iter_mut().for_each(|s| s.close())
    }
}

/// A [`ScalarSource`] computed as `f(values)` from `N` other scalar sources. A NaN result of
/// `f` gives `Error` / `Range`.
pub struct DerivedSensor<S, F, const N: usize> {
    inputs: [S; N],
    f: F,
    quantity: Quantity,
    channel: &'static str,
}

impl<S: ScalarSource, F: FnMut(&[Real; N]) -> Real, const N: usize> DerivedSensor<S, F, N> {
    /// `f` is called with one value per input, in order.
    pub fn new(f: F, inputs: [S; N], quantity: Quantity) -> Result<Self, ConfigError> {
        require(N >= 1, "at least one input is required")?;
        Ok(Self {
            inputs,
            f,
            quantity,
            channel: "",
        })
    }

    /// The same sensor with another channel.
    pub fn with_channel(mut self, channel: &'static str) -> Self {
        self.channel = channel;
        self
    }

    /// The inputs, in the order given to [`DerivedSensor::new`].
    pub fn inputs_mut(&mut self) -> &mut [S; N] {
        &mut self.inputs
    }
}

impl<S: ScalarSource, F: FnMut(&[Real; N]) -> Real, const N: usize> ScalarSource
    for DerivedSensor<S, F, N>
{
    fn quantity(&self) -> Quantity {
        self.quantity
    }
    fn channel(&self) -> &'static str {
        self.channel
    }
    fn read(&mut self) -> Reading {
        let mut values = [0.0; N];
        let mut t = 0;
        let mut quality = Quality::Ok;
        let mut error = None;
        for (i, input) in self.inputs.iter_mut().enumerate() {
            let r = input.read();
            t = if i == 0 { r.t_ms } else { older(t, r.t_ms) };
            quality = quality.worst(r.quality);
            if r.quality == Quality::Error && error.is_none() {
                error = Some(r.error.unwrap_or(ErrorCode::Bus));
            }
            values[i] = r.value;
        }
        if let Some(code) = error {
            return Reading::<Real>::failure(self.quantity, self.channel, t, code);
        }
        let value = (self.f)(&values);
        if value.is_nan() {
            return Reading::<Real>::failure(self.quantity, self.channel, t, ErrorCode::Range);
        }
        Reading {
            quality,
            ..Reading::new(value, self.quantity, self.channel, t)
        }
    }
    fn trigger(&mut self) {
        self.inputs.iter_mut().for_each(|s| s.trigger())
    }
    fn is_ready(&mut self) -> bool {
        self.inputs.iter_mut().all(|s| s.is_ready())
    }
    fn min_interval(&self) -> f64 {
        self.inputs
            .iter()
            .map(|s| s.min_interval())
            .fold(0.0, f64::max)
    }
    fn close(&mut self) {
        self.inputs.iter_mut().for_each(|s| s.close())
    }
}

enum Target<'a> {
    Scalar(&'a mut dyn ScalarSource),
    Sensor(&'a mut dyn Sensor),
}

struct Entry<'a> {
    target: Target<'a>,
    callback: &'a mut dyn FnMut(&Reading<Value>),
    period: i32,
    due: Option<u32>,
}

/// Polls up to `CAP` sources, each at its own drift-free period, without threads.
pub struct Scheduler<'a, C, S, const CAP: usize> {
    clock: C,
    sleep: S,
    entries: [Option<Entry<'a>>; CAP],
    len: usize,
}

impl<'a, C: Clock, S: Sleep, const CAP: usize> Scheduler<'a, C, S, CAP> {
    /// An empty scheduler.
    pub fn new(clock: C, sleep: S) -> Self {
        Self {
            clock,
            sleep,
            entries: core::array::from_fn(|_| None),
            len: 0,
        }
    }

    fn push(
        &mut self,
        target: Target<'a>,
        period_s: f64,
        min_interval: f64,
        callback: &'a mut dyn FnMut(&Reading<Value>),
    ) -> Result<(), ConfigError> {
        let period = period_ms(period_s, min_interval)?;
        require(self.len < CAP, "scheduler is full")?;
        self.entries[self.len] = Some(Entry {
            target,
            callback,
            period,
            due: None,
        });
        self.len += 1;
        Ok(())
    }

    /// Call `callback` with the reading of `source`, once per period.
    pub fn add(
        &mut self,
        source: &'a mut dyn ScalarSource,
        period_s: f64,
        callback: &'a mut dyn FnMut(&Reading<Value>),
    ) -> Result<(), ConfigError> {
        let min_interval = source.min_interval();
        self.push(Target::Scalar(source), period_s, min_interval, callback)
    }

    /// Call `callback` with every reading of `sensor`, once per period.
    pub fn add_sensor(
        &mut self,
        sensor: &'a mut dyn Sensor,
        period_s: f64,
        callback: &'a mut dyn FnMut(&Reading<Value>),
    ) -> Result<(), ConfigError> {
        let min_interval = sensor.min_interval();
        self.push(Target::Sensor(sensor), period_s, min_interval, callback)
    }

    /// Acquire every source that is due; return the seconds until the next one is.
    /// Fails if no source has been added.
    pub fn run_once(&mut self) -> Result<f64, ConfigError> {
        require(self.len > 0, "no sources added")?;
        for e in self.entries.iter_mut().flatten() {
            let now = self.clock.now_ms();
            let due = *e.due.get_or_insert(now);
            let late = ticks_diff(now, due);
            if late < 0 {
                continue;
            }
            let slot = ticks_add(due, late / e.period * e.period);
            e.due = Some(ticks_add(slot, e.period));
            match &mut e.target {
                Target::Scalar(s) => (e.callback)(&s.read().map(Value::Scalar)),
                Target::Sensor(s) => s.read().iter().for_each(|r| (e.callback)(r)),
            }
        }
        let now = self.clock.now_ms();
        let wait = self
            .entries
            .iter()
            .flatten()
            .filter_map(|e| e.due.map(|due| ticks_diff(due, now)))
            .min()
            .unwrap_or(0);
        Ok(f64::from(wait.max(0)) / 1000.0)
    }

    /// Run forever, sleeping between acquisitions. Returns only if no source has been added.
    pub fn run(&mut self) -> ConfigError {
        loop {
            match self.run_once() {
                Ok(wait) => {
                    let ms = (wait * 1000.0 + 0.5) as u32;
                    if ms > 0 {
                        self.sleep.sleep_ms(ms);
                    }
                }
                Err(e) => return e,
            }
        }
    }
}
