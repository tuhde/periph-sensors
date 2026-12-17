//! Golden vectors: every file in testvectors/filters/ against the Rust filters.
#![cfg(feature = "full")]

use periph_sensors::filters::{Ema, Median};
use periph_sensors::filters_full::*;
use periph_sensors::fixed::*;
use periph_sensors::{Filter, Real};
use serde_json::Value as Json;

const CAP: usize = 128;
#[cfg(not(feature = "float32"))]
const TOL: f64 = 1e-9;
#[cfg(feature = "float32")]
const TOL: f64 = 1e-5;

fn number(v: &Json) -> f64 {
    if v.is_null() {
        f64::NAN
    } else {
        v.as_f64().expect("number")
    }
}

#[track_caller]
fn check(got: Real, want: f64, what: &str) {
    #[allow(clippy::useless_conversion)] // Real is f32 with the float32 feature
    let got = f64::from(got);
    let ok = if want.is_nan() {
        got.is_nan()
    } else {
        (got - want).abs() <= TOL.max(TOL * want.abs())
    };
    assert!(ok, "{what}: got {got}, want {want}");
}

fn steps(case: &Json) -> impl Iterator<Item = (u32, f64, &Json)> {
    let input = case["input"].as_array().unwrap();
    let output = case["output"].as_array().unwrap();
    assert_eq!(input.len(), output.len());
    input
        .iter()
        .zip(output)
        .map(|(i, o)| (i["t"].as_u64().unwrap() as u32, number(&i["x"]), o))
}

fn run_float(case: &Json, what: &str, mut f: impl Filter) {
    for (i, (t, x, want)) in steps(case).enumerate() {
        let what = format!("{what} sample {i}");
        let y = f.update(x as Real, t);
        check(y, number(&want["y"]), &what);
        if !y.is_nan() {
            assert_eq!(
                f.suspect(),
                want["suspect"].as_bool().unwrap_or(false),
                "{what}"
            );
        }
    }
}

fn run_stats(case: &Json, what: &str) {
    let mut s = Stats::new();
    for (i, (t, x, want)) in steps(case).enumerate() {
        let what = format!("{what} sample {i}");
        check(s.update(x as Real, t), number(&want["y"]), &what);
        if want.get("count").is_some() {
            assert_eq!(
                u64::from(s.count()),
                want["count"].as_u64().unwrap(),
                "{what}"
            );
            check(s.mean(), number(&want["mean"]), &what);
            check(s.variance(), number(&want["variance"]), &what);
            check(s.min(), number(&want["min"]), &what);
            check(s.max(), number(&want["max"]), &what);
        }
    }
}

fn run_rate(case: &Json, what: &str, mut f: impl RateChanger) {
    for (i, (t, x, want)) in steps(case).enumerate() {
        let got: Vec<Sample> = f.update(x as Real, t).collect();
        let want = want.as_array().unwrap();
        assert_eq!(got.len(), want.len(), "{what} sample {i}");
        for (g, w) in got.iter().zip(want) {
            assert_eq!(
                u64::from(g.t_ms),
                w["t"].as_u64().unwrap(),
                "{what} sample {i}"
            );
            check(g.x, number(&w["y"]), what);
        }
    }
}

fn run_fixed(case: &Json, what: &str, mut update: impl FnMut(i32, u32) -> i32) {
    for (i, (t, x, want)) in steps(case).enumerate() {
        assert_eq!(
            update(x as i32, t),
            number(&want["y"]) as i32,
            "{what} sample {i}"
        );
    }
}

#[test]
fn golden_vectors() {
    let dir = concat!(env!("CARGO_MANIFEST_DIR"), "/../testvectors/filters");
    let mut files: Vec<_> = std::fs::read_dir(dir)
        .unwrap()
        .map(|e| e.unwrap().path())
        .collect();
    files.sort();
    let mut cases = 0;
    for path in files
        .iter()
        .filter(|p| p.extension().is_some_and(|e| e == "json"))
    {
        let doc: Json = serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap();
        let filter = doc["filter"].as_str().unwrap();
        for case in doc["cases"].as_array().unwrap() {
            cases += 1;
            let what = format!("{filter}/{}", case["name"].as_str().unwrap());
            let p = &case["params"];
            let real = |k: &str| number(&p[k]) as Real;
            let real_or = |k: &str, d: Real| p.get(k).map_or(d, |v| number(v) as Real);
            let size = |k: &str| number(&p[k]) as usize;
            let int = |k: &str| number(&p[k]) as i32;
            let (c, w) = (case, what.as_str());
            match filter {
                "ema" => run_float(c, w, Ema::new(real("alpha")).unwrap()),
                "median" => run_float(c, w, Median::<CAP>::new(size("n")).unwrap()),
                "mean" => run_float(c, w, Mean::<CAP>::new(size("n")).unwrap()),
                "trimmed_mean" => {
                    run_float(c, w, TrimmedMean::<CAP>::new(size("n"), size("k")).unwrap())
                }
                "hampel" => run_float(
                    c,
                    w,
                    Hampel::<CAP>::with(
                        size("n"),
                        real_or("n_sigma", 3.0),
                        real_or("min_sigma", 0.0),
                    )
                    .unwrap(),
                ),
                "rate_limiter" => run_float(c, w, RateLimiter::new(real("max_rate")).unwrap()),
                "deadband" => run_float(c, w, Deadband::new(real("width")).unwrap()),
                "hysteresis" => {
                    run_float(c, w, Hysteresis::new(real("low"), real("high")).unwrap())
                }
                "stats" => run_stats(c, w),
                "trend" => run_float(c, w, Trend::<CAP>::new(size("n")).unwrap()),
                "decimate" => run_rate(c, w, Decimate::new(int("m") as u32).unwrap()),
                "resample" => run_rate(c, w, Resample::new(int("period_ms")).unwrap()),
                "ema_fixed" => {
                    let mut f = EmaFixed::new(int("alpha_q15")).unwrap();
                    run_fixed(c, w, |x, t| f.update(x, t))
                }
                "mean_fixed" => {
                    let mut f = MeanFixed::<CAP>::new(size("n")).unwrap();
                    run_fixed(c, w, |x, t| f.update(x, t))
                }
                "median_fixed" => {
                    let mut f = MedianFixed::<CAP>::new(size("n")).unwrap();
                    run_fixed(c, w, |x, t| f.update(x, t))
                }
                "rate_limiter_fixed" => {
                    let mut f = RateLimiterFixed::new(int("max_rate")).unwrap();
                    run_fixed(c, w, |x, t| f.update(x, t))
                }
                "deadband_fixed" => {
                    let mut f = DeadbandFixed::new(int("width")).unwrap();
                    run_fixed(c, w, |x, t| f.update(x, t))
                }
                other => panic!("filter not implemented: {other}"),
            }
        }
    }
    assert!(cases > 0);
}
