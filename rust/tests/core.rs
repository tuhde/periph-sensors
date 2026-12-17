//! Behaviour tests of the Minimal and Full stages.
#![cfg(feature = "full")]

use std::cell::{Cell, RefCell};

use periph_sensors::composite::{DerivedSensor, HealthState as H, RedundantSensor, Scheduler};
use periph_sensors::filters::{Ema, Median};
use periph_sensors::filters_full::*;
use periph_sensors::fixed::*;
use periph_sensors::health::StuckDetector;
use periph_sensors::model::*;
use periph_sensors::source_full::Vector3Source;
use periph_sensors::*;

use Quality as Ql;
use Quantity as Q;

fn near(a: Real, b: Real) -> bool {
    (a - b).abs() < 1e-4
}

/// ScalarSource returning prepared readings.
#[derive(Default)]
struct Scripted {
    items: Vec<Reading>,
    index: usize,
    interval: f64,
}

impl Scripted {
    fn add(mut self, v: Real, t: u32) -> Self {
        self.items.push(Reading::new(v, Q::Temperature, "", t));
        self
    }
    fn add_q(mut self, v: Real, t: u32, quality: Ql) -> Self {
        self.items.push(Reading {
            quality,
            ..Reading::new(v, Q::Temperature, "", t)
        });
        self
    }
    fn error(mut self, code: ErrorCode, t: u32) -> Self {
        self.items
            .push(Reading::<Real>::failure(Q::Temperature, "", t, code));
        self
    }
    fn every(mut self, interval: f64) -> Self {
        self.interval = interval;
        self
    }
}

impl ScalarSource for Scripted {
    fn quantity(&self) -> Q {
        Q::Temperature
    }
    fn read(&mut self) -> Reading {
        self.index += 1;
        self.items[self.index - 1]
    }
    fn min_interval(&self) -> f64 {
        self.interval
    }
}

/// ScalarSource whose value or error is set by the test, also while it is borrowed.
struct Knob {
    value: Cell<Real>,
    error: Cell<Option<ErrorCode>>,
    quantity: Q,
    channel: &'static str,
}

impl Knob {
    fn new(value: Real) -> Self {
        Self::of(value, Q::Temperature, "")
    }
    fn of(value: Real, quantity: Q, channel: &'static str) -> Self {
        Self {
            value: Cell::new(value),
            error: Cell::new(None),
            quantity,
            channel,
        }
    }
    fn fail(&self, code: ErrorCode) {
        self.error.set(Some(code));
    }
    fn ok(&self) {
        self.error.set(None);
    }
}

struct Handle<'a>(&'a Knob);

impl ScalarSource for Handle<'_> {
    fn quantity(&self) -> Q {
        self.0.quantity
    }
    fn channel(&self) -> &'static str {
        self.0.channel
    }
    fn read(&mut self) -> Reading {
        match self.0.error.get() {
            Some(code) => Reading::<Real>::failure(self.0.quantity, self.0.channel, 0, code),
            None => Reading::new(self.0.value.get(), self.0.quantity, self.0.channel, 0),
        }
    }
}

/// A clock that only moves when told to or when something sleeps on it.
#[derive(Default)]
struct Time(Cell<u32>);

impl Time {
    fn at(t: u32) -> Self {
        Self(Cell::new(t))
    }
    fn set(&self, t: u32) {
        self.0.set(t);
    }
    fn add(&self, ms: u32) {
        self.0.set(self.0.get().wrapping_add(ms));
    }
    fn clock(&self) -> impl Fn() -> u32 + '_ {
        || self.0.get()
    }
    fn sleep(&self) -> impl FnMut(u32) + '_ {
        |ms| self.add(ms)
    }
}

/// Sensor with a scalar and a vector; each measurement returns its own ordinal.
struct FakeSensor<'a> {
    time: &'a Time,
    interval: f64,
    measurements: u32,
    last: Option<[Reading<Value>; 2]>,
}

impl<'a> FakeSensor<'a> {
    fn new(time: &'a Time, interval: f64) -> Self {
        Self {
            time,
            interval,
            measurements: 0,
            last: None,
        }
    }
}

impl Sensor for FakeSensor<'_> {
    fn quantities(&self) -> &[(Q, &'static str)] {
        &[(Q::Temperature, ""), (Q::Acceleration, "")]
    }
    fn read(&mut self) -> &[Reading<Value>] {
        let now = self.time.0.get();
        self.measurements += 1;
        let n = self.measurements as Real;
        self.last.insert([
            Reading::new(Value::Scalar(n), Q::Temperature, "", now),
            Reading::new(Value::Vector([n, -n, 0.0]), Q::Acceleration, "", now),
        ])
    }
    fn min_interval(&self) -> f64 {
        self.interval
    }
}

#[test]
fn filter_parameters() {
    assert!(Ema::new(0.0).is_err());
    assert!(Ema::new(1.5).is_err());
    assert!(Ema::new(Real::NAN).is_err());
    assert!(Median::<5>::new(0).is_err());
    assert!(Median::<5>::new(6).is_err());
    assert!(Hampel::<5>::with(5, -1.0, 0.0).is_err());
    assert!(RateLimiter::new(-1.0).is_err());
    assert!(Deadband::new(-1.0).is_err());
    assert!(Hysteresis::new(2.0, 1.0).is_err());
    assert!(Decimate::new(0).is_err());
    assert!(Resample::new(0).is_err());
    assert!(EmaFixed::new(0).is_err());
    assert!(EmaFixed::new(32769).is_err());
    assert!(RateLimiterFixed::new(-1).is_err());
    assert!(DeadbandFixed::new(-1).is_err());
}

#[test]
fn fixed_point_full_range() {
    let mut e = EmaFixed::new(32768).unwrap();
    assert_eq!(e.update(i32::MIN, 0), i32::MIN);
    assert_eq!(e.update(i32::MAX, 1), i32::MAX);
    assert_eq!(e.update(i32::MIN, 2), i32::MIN);
}

#[test]
fn wrapped_error_and_nan_leave_state() {
    let s = Scripted::default()
        .add(10.0, 0)
        .error(ErrorCode::Bus, 1)
        .add(Real::NAN, 2)
        .add(20.0, 3);
    let mut f = Ema::new(0.5).unwrap().filter(s);
    assert_eq!(f.read().value, 10.0);
    assert_eq!(f.read().error, Some(ErrorCode::Bus));
    assert!(f.read().value.is_nan());
    assert_eq!(f.read().value, 15.0);
}

#[test]
fn wrapped_keeps_metadata() {
    let mut s = Scripted::default().add_q(10.0, 7, Ql::Stale);
    s.items[0].uncertainty = Some(2.0);
    let r = Ema::new(0.5).unwrap().filter(s).read();
    assert_eq!(
        (r.t_ms, r.quality, r.uncertainty),
        (7, Ql::Stale, Some(2.0))
    );
}

#[test]
fn filters_chain() {
    let values = [Ok(1.0), Ok(100.0), Ok(2.0)];
    let src = MockSource::new(Q::Pressure, &values);
    let mut f = Ema::new(1.0)
        .unwrap()
        .filter(Median::<3>::new(3).unwrap().filter(src));
    f.read();
    f.read();
    assert_eq!(f.read().value, 2.0);
}

#[test]
fn mock_clock_and_exhaustion() {
    let values = [Ok(1.0), Err(ErrorCode::Timeout)];
    let mut m = MockSource::new(Q::Pressure, &values);
    assert_eq!(m.now(), 0);
    assert_eq!(m.read().t_ms, 0);
    m.advance(250);
    let r = m.read();
    assert_eq!((r.t_ms, r.error), (250, Some(ErrorCode::Timeout)));
    assert!(r.value.is_nan());
    assert_eq!(m.read().error, Some(ErrorCode::NotReady));
    assert_eq!(m.read().error, Some(ErrorCode::NotReady));
}

#[test]
fn channels_select_entries() {
    let time = Time::default();
    let cell = RefCell::new(FakeSensor::new(&time, 0.0));
    let mut t = cell.channel(Q::Temperature, "").unwrap();
    let mut a = cell.vector_channel(Q::Acceleration, "").unwrap();
    assert_eq!(t.read().value, 1.0);
    assert_eq!(a.read().value, [2.0, -2.0, 0.0]);
}

#[test]
fn channel_unknown_or_wrong_kind() {
    let time = Time::default();
    let cell = RefCell::new(FakeSensor::new(&time, 1.0));
    assert!(cell.channel(Q::Pressure, "").is_err());
    assert!(cell.channel(Q::Temperature, "die").is_err());
    assert!(cell.channel(Q::Acceleration, "").is_err());
    assert!(cell.vector_channel(Q::Temperature, "").is_err());
}

#[test]
fn filter_repeat_is_detected_by_t_ms() {
    let s = Scripted::default()
        .every(1.0)
        .add(10.0, 0)
        .add(20.0, 0)
        .add(20.0, 1000);
    let mut f = Ema::new(0.5).unwrap().filter(s);
    assert_eq!(f.read().value, 10.0);
    assert_eq!(f.read().value, 10.0);
    assert_eq!(f.read().value, 15.0);
}

#[test]
fn filter_unrestricted_same_t_is_a_new_sample() {
    let s = Scripted::default().add(10.0, 0).add(20.0, 0);
    let mut f = Ema::new(0.5).unwrap().filter(s);
    f.read();
    assert_eq!(f.read().value, 15.0);
}

#[test]
fn stats_through_a_borrow() {
    let values = [Ok(2.0), Ok(4.0)];
    let mut stats = Stats::new();
    let mut f = (&mut stats).filter(MockSource::new(Q::Voltage, &values));
    f.read();
    f.read();
    assert_eq!(stats.count(), 2);
    assert!(near(stats.mean(), 3.0));
}

#[test]
fn is_stale_by_age() {
    let r = Reading::new(1.0 as Real, Q::Temperature, "", u32::MAX - 499);
    assert!(!is_stale(&r, 500, 1.0));
    assert!(is_stale(&r, 501, 1.0));
}

#[test]
fn unit_helpers() {
    assert!(near(celsius(293.15), 20.0));
    assert!(near(kelvin(20.0), 293.15));
    assert!(near(percent(0.45), 45.0));
    assert!(near(hectopascal(101_325.0), 1013.25));
    assert!(near(ppm(400e-6), 400.0));
    assert!(near(ppb(150e-9), 150.0));
    assert!(near(ug_per_m3(12e-9), 12.0));
}

#[test]
fn quality_order() {
    assert_eq!(Ql::Ok.worst(Ql::Suspect), Ql::Suspect);
    assert_eq!(Ql::Stale.worst(Ql::Suspect), Ql::Stale);
    assert_eq!(Ql::Stale.worst(Ql::Error), Ql::Error);
}

#[test]
fn ticks_wrap() {
    assert_eq!(ticks_add(u32::MAX, 2), 1);
    assert_eq!(ticks_diff(1, u32::MAX), 2);
    assert_eq!(ticks_diff(u32::MAX, 1), -2);
}

/// Acquisition times of a poller: the clock is read after each `next()`.
fn poller<'a>(time: &'a Time, period_s: f64, knob: &'a Knob) -> impl FnMut() -> u32 + 'a {
    let mut p = Poller::new(Handle(knob), period_s, time.clock(), time.sleep()).unwrap();
    move || {
        p.next();
        time.0.get()
    }
}

#[test]
fn poller_t0_at_first_next() {
    let (time, k) = (Time::default(), Knob::new(20.0));
    let mut next = poller(&time, 1.0, &k);
    time.set(700);
    assert_eq!(next(), 700);
    assert_eq!(next(), 1700);
}

#[test]
fn poller_no_drift() {
    let (time, k) = (Time::default(), Knob::new(20.0));
    let mut next = poller(&time, 1.0, &k);
    next();
    time.add(300);
    assert_eq!(next(), 1000);
    time.add(999);
    assert_eq!(next(), 2000);
}

#[test]
fn poller_spec_example() {
    let (time, k) = (Time::default(), Knob::new(20.0));
    let mut next = poller(&time, 1.0, &k);
    next();
    time.set(3400);
    assert_eq!(next(), 3400);
    assert_eq!(next(), 4000);
}

#[test]
fn poller_across_wrap() {
    let (time, k) = (Time::at(u32::MAX - 1499), Knob::new(20.0));
    let mut next = poller(&time, 1.0, &k);
    assert_eq!(next(), u32::MAX - 1499);
    assert_eq!(next(), u32::MAX - 499);
    assert_eq!(next(), 500);
}

#[test]
fn poller_sensor_yields_all() {
    let time = Time::default();
    let mut s = FakeSensor::new(&time, 0.0);
    {
        let mut p = SensorPoller::new(&mut s, 1.0, time.clock(), time.sleep()).unwrap();
        assert_eq!(p.next().unwrap().quantity, Q::Temperature);
        assert_eq!(p.next().unwrap().quantity, Q::Acceleration);
        assert_eq!(time.0.get(), 0);
        assert_eq!(p.next().unwrap().t_ms, 1000);
    }
    assert_eq!(s.measurements, 2);
}

#[test]
fn poller_period() {
    // Observed through the sleep between the first two slots.
    let period = |period_s: f64, interval: f64| {
        let time = Time::default();
        let s = Scripted::default().every(interval).add(0.0, 0).add(0.0, 0);
        let mut p = Poller::new(s, period_s, time.clock(), time.sleep()).unwrap();
        p.next();
        p.next();
        time.0.get()
    };
    assert_eq!(period(0.1, 0.0), 100);
    assert_eq!(period(0.0001, 0.0), 1);
    assert_eq!(period(0.0015, 0.0), 2);
    assert_eq!(period(3600.0, 0.0), 3_600_000);
    assert_eq!(period(1.0, 2.0), 2000);
}

#[test]
fn poller_bad_period() {
    let k = Knob::new(20.0);
    for period in [0.0, -1.0, f64::NAN, 1e10] {
        assert!(
            Poller::new(Handle(&k), period, || 0, |_| {}).is_err(),
            "{period}"
        );
    }
}

#[test]
fn hampel_wrapped_marks_suspect() {
    let s = Scripted::default()
        .add(10.0, 0)
        .add(10.0, 1)
        .add(10.0, 2)
        .add(99.0, 3);
    let mut f = Hampel::<5>::new(5).unwrap().filter(s);
    for _ in 0..3 {
        assert_eq!(f.read().quality, Ql::Ok);
    }
    let r = f.read();
    assert_eq!((r.value, r.quality), (10.0, Ql::Suspect));
}

#[test]
fn decimate_wrapped() {
    let s = Scripted::default()
        .add(10.0, 0)
        .add(20.0, 1)
        .error(ErrorCode::Bus, 2);
    let mut f = Decimate::new(2).unwrap().filter(s);
    let a = f.read();
    assert_eq!((a.error, a.t_ms), (Some(ErrorCode::NotReady), 0));
    let b = f.read();
    assert_eq!((b.value, b.t_ms), (15.0, 1));
    assert_eq!(f.read().error, Some(ErrorCode::Bus));
}

#[test]
fn resample_wrapped_drains_before_reading() {
    let mut s = Scripted::default().add(0.0, 0).add(30.0, 300);
    {
        let mut f = Resample::new(100).unwrap().filter(&mut s);
        assert_eq!(f.read().t_ms, 0);
        let a = f.read();
        assert_eq!(a.t_ms, 100);
        assert!(near(a.value, 10.0));
        assert_eq!(f.read().t_ms, 200);
        assert_eq!(f.read().t_ms, 300);
    }
    assert_eq!(s.index, 2);
}

#[test]
fn resample_long_gap_is_lazy() {
    let mut rs = Resample::new(1).unwrap();
    assert_eq!(rs.update(0.0, 0).count(), 1);
    assert_eq!(rs.update(1.0, 2_000_000_000).next().unwrap().t_ms, 1);
    assert!(std::mem::size_of::<Resample>() < 128);
}

#[test]
fn resample_first_output_survives_an_undrained_update() {
    let mut rs = Resample::new(100).unwrap();
    let _ = rs.update(5.0, 0);
    let times: Vec<u32> = rs.update(6.0, 100).map(|s| s.t_ms).collect();
    assert_eq!(times, [0, 100]);
}

#[test]
fn rate_changer_quality() {
    let s = Scripted::default()
        .add_q(10.0, 0, Ql::Suspect)
        .add(20.0, 1)
        .add(30.0, 2)
        .add(40.0, 3);
    let mut f = Decimate::new(2).unwrap().filter(s);
    f.read();
    assert_eq!(f.read().quality, Ql::Suspect);
    f.read();
    assert_eq!(f.read().quality, Ql::Ok);
}

#[test]
fn rate_changer_ignores_cached_repeat() {
    let s = Scripted::default()
        .every(1.0)
        .add(10.0, 0)
        .add(10.0, 0)
        .add(20.0, 1000);
    let mut f = Decimate::new(2).unwrap().filter(s);
    assert_eq!(f.read().error, Some(ErrorCode::NotReady));
    assert_eq!(f.read().error, Some(ErrorCode::NotReady));
    assert_eq!(f.read().value, 15.0);
}

#[test]
fn stuck_detector() {
    let s = Scripted::default()
        .add(5.0, 0)
        .add(5.0, 1)
        .error(ErrorCode::Bus, 2)
        .add(5.0, 3)
        .add(6.0, 4);
    let mut d = StuckDetector::<_, 3>::new(s, 3, 0.0).unwrap();
    for want in [Ql::Ok, Ql::Ok, Ql::Error, Ql::Suspect, Ql::Ok] {
        assert_eq!(d.read().quality, want);
    }
}

#[test]
fn stuck_detector_epsilon() {
    let s = Scripted::default().add(5.0, 0).add(5.05, 1);
    let mut d = StuckDetector::<_, 2>::new(s, 2, 0.1).unwrap();
    d.read();
    assert_eq!(d.read().quality, Ql::Suspect);
    assert!(StuckDetector::<_, 2>::new(Scripted::default(), 1, 0.0).is_err());
    assert!(StuckDetector::<_, 2>::new(Scripted::default(), 2, -1.0).is_err());
}

#[test]
fn stuck_detector_ignores_cached_repeat() {
    let s = Scripted::default().every(1.0).add(5.0, 0).add(5.0, 0);
    let mut d = StuckDetector::<_, 2>::new(s, 2, 0.0).unwrap();
    d.read();
    assert_eq!(d.read().quality, Ql::Ok);
}

fn redundant<const N: usize>(
    knobs: [&Knob; N],
    max_deviation: Real,
) -> RedundantSensor<Handle<'_>, fn() -> u32, N> {
    RedundantSensor::new(knobs.map(Handle), (|| 0) as fn() -> u32)
        .unwrap()
        .max_deviation(max_deviation)
        .unwrap()
}

fn reads(r: &mut impl ScalarSource, n: usize) {
    for _ in 0..n {
        r.read();
    }
}

#[test]
fn redundant_strategies() {
    let (a, b, c) = (Knob::new(1.0), Knob::new(2.0), Knob::new(6.0));
    let make = || RedundantSensor::new([Handle(&a), Handle(&b), Handle(&c)], || 0).unwrap();
    assert_eq!(make().read().value, 2.0);
    assert_eq!(make().mean().read().value, 3.0);
    assert!(near(
        make().weights([2.0, 1.0, 1.0]).unwrap().read().value,
        2.5
    ));
}

#[test]
fn redundant_arguments() {
    let (a, b) = (Knob::new(1.0), Knob::new(2.0));
    let make = || RedundantSensor::new([Handle(&a), Handle(&b)], || 0).unwrap();
    assert!(make().weights([1.0, 0.0]).is_err());
    assert!(make().max_deviation(-1.0).is_err());
    assert!(make().fail_after(0).is_err());
    assert!(make().recover_after(0).is_err());
    assert!(make().stale_after(-1.0).is_err());
    let p = Knob::of(1.0, Q::Pressure, "");
    assert!(RedundantSensor::new([Handle(&a), Handle(&p)], || 0).is_err());
    let (c, e) = (
        Knob::of(1.0, Q::Co2, ""),
        Knob::of(1.0, Q::Co2, "equivalent"),
    );
    assert!(RedundantSensor::new([Handle(&c), Handle(&e)], || 0).is_err());
}

#[test]
fn redundant_mixed_source_types() {
    let k = Knob::new(10.0);
    let values = [Ok(20.0)];
    let (mut a, mut b) = (Handle(&k), MockSource::new(Q::Temperature, &values));
    let sources: [&mut dyn ScalarSource; 2] = [&mut a, &mut b];
    assert_eq!(
        RedundantSensor::new(sources, || 0).unwrap().read().value,
        15.0
    );
}

#[test]
fn redundant_excludes_and_readmits() {
    let (a, b, c) = (Knob::new(20.0), Knob::new(20.0), Knob::new(20.0));
    let mut r = redundant([&a, &b, &c], 1.0);
    c.fail(ErrorCode::Bus);
    r.read();
    assert_eq!(r.health()[2].state, H::Suspect);
    reads(&mut r, 2);
    assert_eq!(
        (r.health()[2].state, r.health()[2].last_error),
        (H::Excluded, Some(ErrorCode::Bus))
    );
    c.ok();
    reads(&mut r, 2);
    assert_eq!(r.health()[2].state, H::Excluded);
    r.read();
    assert_eq!(r.health()[2].state, H::Ok);
}

#[test]
fn redundant_outlier() {
    let (a, b, c) = (Knob::new(20.0), Knob::new(20.0), Knob::new(30.0));
    let mut r = redundant([&a, &b, &c], 1.0).mean();
    assert_eq!(r.read().value, 20.0);
    assert_eq!(r.health()[2].bad, 1);
}

#[test]
fn redundant_excluded_must_agree_to_recover() {
    let (a, b, c) = (Knob::new(20.0), Knob::new(20.0), Knob::new(30.0));
    let mut r = redundant([&a, &b, &c], 1.0);
    reads(&mut r, 10);
    assert_eq!(r.health()[2].state, H::Excluded);
    c.value.set(20.0);
    reads(&mut r, 3);
    assert_eq!(r.health()[2].state, H::Ok);
}

#[test]
fn redundant_recovers_after_common_outage() {
    let (a, b, c) = (Knob::new(20.0), Knob::new(20.0), Knob::new(20.0));
    let mut r = redundant([&a, &b, &c], 1.0);
    [&a, &b, &c].iter().for_each(|k| k.fail(ErrorCode::Bus));
    reads(&mut r, 3);
    a.ok();
    reads(&mut r, 3);
    assert_eq!(r.health()[0].state, H::Ok);
    assert_eq!(r.health()[1].state, H::Excluded);
    b.ok();
    c.ok();
    reads(&mut r, 3);
    assert_eq!(r.health()[1].state, H::Ok);
    assert_eq!(r.health()[2].state, H::Ok);
}

#[test]
fn redundant_single_source_recovers() {
    let a = Knob::new(20.0);
    let mut r = redundant([&a], 1.0);
    a.fail(ErrorCode::Bus);
    reads(&mut r, 3);
    a.ok();
    reads(&mut r, 3);
    assert_eq!(r.read().quality, Ql::Ok);
}

#[test]
fn redundant_broken_source_is_not_readmitted_alone() {
    let (a, b, c) = (Knob::new(20.0), Knob::new(20.0), Knob::new(30.0));
    let mut r = redundant([&a, &b, &c], 1.0);
    reads(&mut r, 4);
    a.fail(ErrorCode::Bus);
    b.fail(ErrorCode::Bus);
    reads(&mut r, 10);
    assert_eq!(r.health()[2].state, H::Excluded);
    assert_eq!(r.read().error, Some(ErrorCode::NotReady));
}

#[test]
fn redundant_disagreeing_majority_recovers() {
    let (a, b, c) = (Knob::new(20.0), Knob::new(20.0), Knob::new(30.0));
    let mut r = redundant([&a, &b, &c], 1.0);
    reads(&mut r, 3);
    for k in [&a, &b] {
        k.value.set(50.0);
        k.fail(ErrorCode::Bus);
    }
    reads(&mut r, 3);
    a.ok();
    b.ok();
    reads(&mut r, 3);
    assert_eq!(r.health()[0].state, H::Ok);
    assert_eq!(r.health()[1].state, H::Ok);
    assert_eq!(r.health()[2].state, H::Excluded);
}

#[test]
fn redundant_two_disagree() {
    let (a, b) = (Knob::new(20.0), Knob::new(30.0));
    assert_eq!(redundant([&a, &b], 1.0).read().quality, Ql::Suspect);
    let mut unchecked = RedundantSensor::new([Handle(&a), Handle(&b)], || 0).unwrap();
    assert_eq!(unchecked.read().quality, Ql::Ok);
}

#[test]
fn redundant_stale() {
    let (a, b) = (
        Scripted::default().add(10.0, 0),
        Scripted::default().add(20.0, 5000),
    );
    let mut r = RedundantSensor::new([a, b], || 5500)
        .unwrap()
        .stale_after(1.0)
        .unwrap();
    assert_eq!(r.read().value, 20.0);
}

#[test]
fn redundant_oldest_time() {
    let (a, b) = (
        Scripted::default().add(10.0, u32::MAX - 5),
        Scripted::default().add(20.0, 10),
    );
    let mut r = RedundantSensor::new([a, b], || 20).unwrap();
    assert_eq!(r.read().t_ms, u32::MAX - 5);
}

#[test]
fn derived() {
    let (a, b) = (Knob::new(3.0), Knob::new(4.0));
    let mut d = DerivedSensor::new(
        |v: &[Real; 2]| v[0] * v[1],
        [Handle(&a), Handle(&b)],
        Q::Power,
    )
    .unwrap();
    let r = d.read();
    assert_eq!((r.value, r.quantity), (12.0, Q::Power));
}

#[test]
fn derived_errors() {
    let (a, b) = (Knob::new(3.0), Knob::new(4.0));
    let mut nan = DerivedSensor::new(
        |_: &[Real; 2]| Real::NAN,
        [Handle(&a), Handle(&b)],
        Q::Power,
    )
    .unwrap();
    assert_eq!(nan.read().error, Some(ErrorCode::Range));
    b.fail(ErrorCode::Timeout);
    assert_eq!(nan.read().error, Some(ErrorCode::Timeout));
}

#[test]
fn derived_worst_quality_and_oldest_time() {
    let inputs = [
        Scripted::default().add_q(1.0, 200, Ql::Suspect),
        Scripted::default().add_q(2.0, 100, Ql::Stale),
    ];
    let mut d = DerivedSensor::new(|v: &[Real; 2]| v[0] + v[1], inputs, Q::Power).unwrap();
    let r = d.read();
    assert_eq!((r.quality, r.t_ms), (Ql::Stale, 100));
}

#[test]
fn scheduler_independent_periods() {
    let time = Time::default();
    let (ka, kb) = (Knob::new(1.0), Knob::new(2.0));
    let (mut a, mut b) = (Handle(&ka), Handle(&kb));
    let (na, nb) = (Cell::new(0), Cell::new(0));
    let mut ca = |_: &Reading<Value>| na.set(na.get() + 1);
    let mut cb = |_: &Reading<Value>| nb.set(nb.get() + 1);
    let mut sch = Scheduler::<_, _, 2>::new(time.clock(), time.sleep());
    sch.add(&mut a, 1.0, &mut ca).unwrap();
    sch.add(&mut b, 2.5, &mut cb).unwrap();
    assert_eq!(sch.run_once(), Ok(1.0));
    assert_eq!((na.get(), nb.get()), (1, 1));
    time.set(1000);
    assert_eq!(sch.run_once(), Ok(1.0));
    assert_eq!((na.get(), nb.get()), (2, 1));
    time.set(2000);
    assert_eq!(sch.run_once(), Ok(0.5));
    time.set(2500);
    sch.run_once().unwrap();
    assert_eq!((na.get(), nb.get()), (3, 2));
}

#[test]
fn scheduler_skips_missed_slots() {
    let time = Time::default();
    let k = Knob::new(1.0);
    let mut a = Handle(&k);
    let n = Cell::new(0);
    let mut cb = |_: &Reading<Value>| n.set(n.get() + 1);
    let mut sch = Scheduler::<_, _, 1>::new(time.clock(), time.sleep());
    sch.add(&mut a, 1.0, &mut cb).unwrap();
    sch.run_once().unwrap();
    time.set(3400);
    assert_eq!(sch.run_once(), Ok(0.6));
    assert_eq!(n.get(), 2);
}

#[test]
fn scheduler_across_wrap() {
    let time = Time::at(u32::MAX - 499);
    let k = Knob::new(1.0);
    let mut a = Handle(&k);
    let n = Cell::new(0);
    let mut cb = |_: &Reading<Value>| n.set(n.get() + 1);
    let mut sch = Scheduler::<_, _, 1>::new(time.clock(), time.sleep());
    sch.add(&mut a, 1.0, &mut cb).unwrap();
    sch.run_once().unwrap();
    time.add(999);
    sch.run_once().unwrap();
    assert_eq!(n.get(), 1);
    time.add(1);
    sch.run_once().unwrap();
    assert_eq!(n.get(), 2);
}

#[test]
fn scheduler_sensor() {
    let time = Time::default();
    let mut s = FakeSensor::new(&time, 0.0);
    let n = Cell::new(0);
    let mut cb = |_: &Reading<Value>| n.set(n.get() + 1);
    let mut sch = Scheduler::<_, _, 1>::new(time.clock(), time.sleep());
    sch.add_sensor(&mut s, 1.0, &mut cb).unwrap();
    sch.run_once().unwrap();
    assert_eq!(n.get(), 2);
}

#[test]
fn scheduler_arguments() {
    let time = Time::default();
    let k = Knob::new(1.0);
    let (mut a, mut b, mut c) = (Handle(&k), Handle(&k), Handle(&k));
    let (mut ca, mut cb, mut cc) = (
        |_: &Reading<Value>| {},
        |_: &Reading<Value>| {},
        |_: &Reading<Value>| {},
    );
    let mut sch = Scheduler::<_, _, 1>::new(time.clock(), time.sleep());
    assert!(sch.run_once().is_err());
    assert!(sch.add(&mut a, 0.0, &mut ca).is_err());
    sch.add(&mut b, 1.0, &mut cb).unwrap();
    assert!(sch.add(&mut c, 1.0, &mut cc).is_err());
}
