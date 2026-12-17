// Golden vectors and behaviour tests of the Minimal and Full stages.
#include <periph_sensors_full.h>

#include <math.h>
#include <memory>

#include "test.h"
#include "vectors.h"

using namespace periph_sensors;

namespace {

#ifdef PERIPH_SENSORS_FLOAT32
const double REL_TOL = 1e-5, ABS_TOL = 1e-5;
#else
const double REL_TOL = 1e-9, ABS_TOL = 1e-9;
#endif

bool close_to(double y, double expected) {
    if (expected != expected) return y != y;
    double tol = REL_TOL * fabs(expected);
    return fabs(y - expected) <= (tol > ABS_TOL ? tol : ABS_TOL);
}
bool near(double a, double b) { return fabs(a - b) < 1e-4; }

typedef Quantity Q;
const size_t CAP = 128;

double param(const VecCase& c, const char* key, double fallback = NAN) {
    auto it = c.params.find(key);
    if (it != c.params.end()) return it->second;
    if (fallback != fallback) {
        printf("  %s/%s: missing parameter %s\n", c.filter.c_str(), c.name.c_str(), key);
        failures()++;
    }
    return fallback;
}

void fail_at(const VecCase& c, size_t i, double got, double want) {
    printf("  %s/%s sample %zu: got %.12g, want %.12g\n", c.filter.c_str(), c.name.c_str(), i, got,
           want);
    failures()++;
}

void run_float(const VecCase& c, Filter& f, Stats* stats = nullptr) {
    for (size_t i = 0; i < c.steps.size(); i++) {
        const VecStep& s = c.steps[i];
        real y = f.update((real)s.x, s.t);
        const VecOut& want = s.out.at(0);
        if (!close_to(y, want.y)) fail_at(c, i, y, want.y);
        if (y == y) CHECK(f.suspect() == want.suspect);
        if (stats && !want.extra.empty()) {
            CHECK(stats->count() == want.extra.at("count"));
            CHECK(close_to(stats->mean(), want.extra.at("mean")));
            CHECK(close_to(stats->variance(), want.extra.at("variance")));
            CHECK(close_to(stats->min(), want.extra.at("min")));
            CHECK(close_to(stats->max(), want.extra.at("max")));
        }
    }
}

template <class F>
void run_fixed(const VecCase& c, F f) {
    for (size_t i = 0; i < c.steps.size(); i++) {
        int32_t y = f.update((int32_t)c.steps[i].x, c.steps[i].t);
        if (y != (int32_t)c.steps[i].out.at(0).y) fail_at(c, i, y, c.steps[i].out.at(0).y);
    }
}

void run_rate(const VecCase& c, RateChanger& f) {
    for (size_t i = 0; i < c.steps.size(); i++) {
        f.update((real)c.steps[i].x, c.steps[i].t);
        Sample s;
        size_t k = 0;
        const auto& want = c.steps[i].out;
        while (f.next(s)) {
            if (k < want.size()) {
                CHECK(s.t_ms == want[k].t);
                if (!close_to(s.x, want[k].y)) fail_at(c, i, s.x, want[k].y);
            }
            k++;
        }
        if (k != want.size()) fail_at(c, i, (double)k, (double)want.size());
    }
}

uint32_t g_now = 0;
Clock test_clock() {
    return Clock{[](void*) { return g_now; }, nullptr};
}
Sleep test_sleep() {
    return Sleep{[](void*, uint32_t ms) { g_now += ms; }, nullptr};
}

/** Sensor with two channels; each measurement returns its own ordinal. */
class FakeSensor : public CachedSensor<2> {
public:
    explicit FakeSensor(double interval) : CachedSensor<2>(test_clock()), interval_(interval) {}
    size_t quantity_count() const override { return 2; }
    QuantityChannel quantity_at(size_t i) const override {
        return {i ? Q::HUMIDITY_REL : Q::TEMPERATURE, ""};
    }
    double min_interval() const override { return interval_; }
    int measurements = 0;

protected:
    void measure(uint32_t t, Reading* out) override {
        measurements++;
        out[0] = Reading::of(measurements, Q::TEMPERATURE, t);
        out[1] = Reading::of(-measurements, Q::HUMIDITY_REL, t);
    }

private:
    double interval_;
};

/** ScalarSource returning prepared readings. */
class Scripted : public ScalarSource {
public:
    std::vector<Reading> items;
    size_t index = 0;
    double interval = 0;
    Scripted& add(real v, uint32_t t, Quality q = Quality::OK) {
        items.push_back(Reading::of(v, Q::TEMPERATURE, t, "", q));
        return *this;
    }
    Scripted& error(ErrorCode e, uint32_t t) {
        items.push_back(Reading::failure(Q::TEMPERATURE, t, "", e));
        return *this;
    }
    Reading read() override { return items.at(index++); }
    QuantityChannel quantity_at(size_t) const override { return {Q::TEMPERATURE, ""}; }
    double min_interval() const override { return interval; }
};

/** ScalarSource whose value or error is set by the test. */
class Knob : public ScalarSource {
public:
    real value = 20;
    ErrorCode code = ErrorCode::NONE;
    Quantity quantity = Q::TEMPERATURE;
    const char* ch = "";
    Reading read() override {
        if (code != ErrorCode::NONE) return Reading::failure(quantity, g_now, ch, code);
        return Reading::of(value, quantity, g_now, ch);
    }
    QuantityChannel quantity_at(size_t) const override { return {quantity, ch}; }
};

RedundantOptions options(real max_deviation = (real)NAN) {
    RedundantOptions o;
    o.max_deviation = max_deviation;
    o.clock = test_clock();
    return o;
}

typedef SourceHealth::State H;

}  // namespace

TEST(golden_vectors) {
    size_t cases = 0;
    for (const VecCase& c : vector_cases()) {
        cases++;
        const std::string& f = c.filter;
        auto size = [&](const char* k) { return (size_t)param(c, k); };
        auto r = [&](const char* k) { return (real)param(c, k); };
        if (f == "ema") { Ema x(r("alpha")); run_float(c, x); }
        else if (f == "median") { Median<CAP> x(size("n")); run_float(c, x); }
        else if (f == "mean") { Mean<CAP> x(size("n")); run_float(c, x); }
        else if (f == "trimmed_mean") { TrimmedMean<CAP> x(size("n"), size("k")); run_float(c, x); }
        else if (f == "hampel") {
            Hampel<CAP> x(size("n"), (real)param(c, "n_sigma", 3), (real)param(c, "min_sigma", 0));
            run_float(c, x);
        }
        else if (f == "rate_limiter") { RateLimiter x(r("max_rate")); run_float(c, x); }
        else if (f == "deadband") { Deadband x(r("width")); run_float(c, x); }
        else if (f == "hysteresis") { Hysteresis x(r("low"), r("high")); run_float(c, x); }
        else if (f == "stats") { Stats x; run_float(c, x, &x); }
        else if (f == "trend") { Trend<CAP> x(size("n")); run_float(c, x); }
        else if (f == "decimate") { Decimate x((uint32_t)param(c, "m")); run_rate(c, x); }
        else if (f == "resample") { Resample x((int32_t)param(c, "period_ms")); run_rate(c, x); }
        else if (f == "ema_fixed") run_fixed(c, EmaFixed((int32_t)param(c, "alpha_q15")));
        else if (f == "mean_fixed") run_fixed(c, MeanFixed<CAP>(size("n")));
        else if (f == "median_fixed") run_fixed(c, MedianFixed<CAP>(size("n")));
        else if (f == "rate_limiter_fixed") run_fixed(c, RateLimiterFixed((int32_t)param(c, "max_rate")));
        else if (f == "deadband_fixed") run_fixed(c, DeadbandFixed((int32_t)param(c, "width")));
        else {
            printf("  filter not implemented: %s\n", f.c_str());
            failures()++;
        }
    }
    CHECK(cases > 0);
}

TEST(filter_parameters) {
    CHECK_THROWS(Ema(0));
    CHECK_THROWS(Ema((real)1.5));
    CHECK_THROWS(Ema((real)NAN));
    CHECK_THROWS(Median<5>(0));
    CHECK_THROWS(Median<5>(6));
    CHECK_THROWS(Hampel<5>(5, -1));
    CHECK_THROWS(RateLimiter(-1));
    CHECK_THROWS(Deadband(-1));
    CHECK_THROWS(Hysteresis(2, 1));
    CHECK_THROWS(Decimate(0));
    CHECK_THROWS(Resample(0));
    CHECK_THROWS(EmaFixed(0));
    CHECK_THROWS(EmaFixed(32769));
    CHECK_THROWS(RateLimiterFixed(-1));
    CHECK_THROWS(DeadbandFixed(-1));
}

TEST(fixed_point_full_range) {
    EmaFixed e(32768);
    CHECK(e.update(INT32_MIN, 0) == INT32_MIN);
    CHECK(e.update(INT32_MAX, 1) == INT32_MAX);
    CHECK(e.update(INT32_MIN, 2) == INT32_MIN);
}

TEST(wrapped_error_and_nan_leave_state) {
    Scripted s;
    s.add(10, 0).error(ErrorCode::BUS, 1).add((real)NAN, 2).add(20, 3);
    Ema ema((real)0.5);
    Filtered f = ema.filter(s);
    CHECK(f.read().scalar() == 10);
    Reading e = f.read();
    CHECK(e.quality == Quality::ERROR && e.error == ErrorCode::BUS);
    Reading n = f.read();
    CHECK(n.scalar() != n.scalar());
    CHECK(f.read().scalar() == 15);
}

TEST(wrapped_keeps_metadata) {
    Scripted s;
    s.add(10, 7, Quality::STALE);
    s.items[0].has_uncertainty = true;
    s.items[0].uncertainty = 2;
    Ema ema((real)0.5);
    Filtered f = ema.filter(s);
    Reading r = f.read();
    CHECK(r.t_ms == 7 && r.quality == Quality::STALE && r.has_uncertainty && r.uncertainty == 2);
}

TEST(mock_clock_and_exhaustion) {
    const MockValue values[] = {1.0, ErrorCode::TIMEOUT};
    MockSource m(Q::PRESSURE, values);
    CHECK(m.now() == 0);
    CHECK(m.read().t_ms == 0);
    m.advance(250);
    Reading r = m.read();
    CHECK(r.t_ms == 250 && r.error == ErrorCode::TIMEOUT && r.scalar() != r.scalar());
    CHECK(m.read().error == ErrorCode::NOT_READY);
    CHECK(m.read().error == ErrorCode::NOT_READY);
    CHECK_THROWS(m.advance(-1));
}

TEST(sensor_min_interval) {
    g_now = 1000;
    FakeSensor s(1);
    Reading out[2];
    CHECK(s.read(out, 2) == 2 && out[0].scalar() == 1);
    g_now = 1999;
    s.read(out, 2);
    CHECK(s.measurements == 1 && out[0].t_ms == 1000);
    g_now = 2000;
    s.read(out, 2);
    CHECK(s.measurements == 2 && out[0].t_ms == 2000);
}

TEST(sensor_min_interval_across_wrap) {
    g_now = UINT32_MAX - 100;
    FakeSensor s(1);
    s.read_at(0);
    g_now += 500;
    s.read_at(0);
    CHECK(s.measurements == 1);
    g_now += 500;
    s.read_at(0);
    CHECK(s.measurements == 2);
}

TEST(sensor_unrestricted) {
    g_now = 0;
    FakeSensor s(0);
    s.read_at(0);
    s.read_at(0);
    CHECK(s.measurements == 2);
}

TEST(channels_share_measurement) {
    g_now = 0;
    FakeSensor s(1);
    ScalarChannel t = s.channel(Q::TEMPERATURE), h = s.channel(Q::HUMIDITY_REL);
    CHECK(t.read().scalar() == 1);
    CHECK(h.read().scalar() == -1);
    CHECK(s.measurements == 1);
}

TEST(channel_unknown_or_wrong_kind) {
    FakeSensor s(1);
    CHECK_THROWS(s.channel(Q::PRESSURE));
    CHECK_THROWS(s.channel(Q::TEMPERATURE, "die"));
    CHECK_THROWS(vector_channel(s, Q::TEMPERATURE));
}

TEST(filter_repeat_is_detected_by_t_ms) {
    Scripted s;
    s.interval = 1;
    s.add(10, 0).add(20, 0).add(20, 1000);
    Ema ema((real)0.5);
    Filtered f = ema.filter(s);
    CHECK(f.read().scalar() == 10);
    CHECK(f.read().scalar() == 10);
    CHECK(f.read().scalar() == 15);
}

TEST(filter_unrestricted_same_t_is_a_new_sample) {
    Scripted s;
    s.add(10, 0).add(20, 0);
    Ema ema((real)0.5);
    Filtered f = ema.filter(s);
    f.read();
    CHECK(f.read().scalar() == 15);
}

TEST(is_stale_by_age) {
    Reading r = Reading::of(1, Q::TEMPERATURE, UINT32_MAX - 499);
    CHECK(!is_stale(r, 500, 1));
    CHECK(is_stale(r, 501, 1));
}

TEST(unit_helpers) {
    CHECK(near(celsius((real)293.15), 20));
    CHECK(near(kelvin(20), 293.15));
    CHECK(near(percent((real)0.45), 45));
    CHECK(near(hectopascal(101325), 1013.25));
    CHECK(near(ppm((real)400e-6), 400));
    CHECK(near(ppb((real)150e-9), 150));
    CHECK(near(ug_per_m3((real)12e-9), 12));
}

TEST(quality_order) {
    CHECK(worst(Quality::OK, Quality::SUSPECT) == Quality::SUSPECT);
    CHECK(worst(Quality::STALE, Quality::SUSPECT) == Quality::STALE);
    CHECK(worst(Quality::STALE, Quality::ERROR) == Quality::ERROR);
}

TEST(ticks_wrap) {
    CHECK(ticks_add(UINT32_MAX, 2) == 1);
    CHECK(ticks_diff(1, UINT32_MAX) == 2);
    CHECK(ticks_diff(UINT32_MAX, 1) == -2);
}

TEST(poller_t0_at_first_next) {
    g_now = 0;
    Knob k;
    Poller p(k, 1, test_clock(), test_sleep());
    g_now = 700;
    CHECK(p.next().t_ms == 700);
    CHECK(p.next().t_ms == 1700);
}

TEST(poller_no_drift) {
    g_now = 0;
    Knob k;
    Poller p(k, 1, test_clock(), test_sleep());
    p.next();
    g_now += 300;
    CHECK(p.next().t_ms == 1000);
    g_now += 999;
    CHECK(p.next().t_ms == 2000);
}

TEST(poller_spec_example) {
    g_now = 0;
    Knob k;
    Poller p(k, 1, test_clock(), test_sleep());
    p.next();
    g_now = 3400;
    CHECK(p.next().t_ms == 3400);
    CHECK(p.next().t_ms == 4000);
}

TEST(poller_sensor_yields_all) {
    g_now = 0;
    FakeSensor s(0);
    Poller p(s, 1, test_clock(), test_sleep());
    CHECK(p.next().quantity == Q::TEMPERATURE);
    CHECK(p.next().quantity == Q::HUMIDITY_REL);
    CHECK(s.measurements == 1);
    CHECK(p.next().t_ms == 1000);
}

TEST(poller_period) {
    Knob k;
    CHECK(detail::period_ms(0.1, k) == 100);
    CHECK(detail::period_ms(0.0001, k) == 1);
    CHECK(detail::period_ms(0.0015, k) == 2);
    CHECK(detail::period_ms(3600, k) == 3600000);
    FakeSensor s(2);
    CHECK(detail::period_ms(1, s) == 2000);
}

TEST(poller_bad_period) {
    Knob k;
    CHECK_THROWS(Poller(k, 0));
    CHECK_THROWS(Poller(k, -1));
    CHECK_THROWS(Poller(k, NAN));
    CHECK_THROWS(Poller(k, 1e10));
}

TEST(poller_across_wrap) {
    g_now = UINT32_MAX - 1499;
    Knob k;
    Poller p(k, 1, test_clock(), test_sleep());
    CHECK(p.next().t_ms == UINT32_MAX - 1499);
    CHECK(p.next().t_ms == UINT32_MAX - 499);
    CHECK(p.next().t_ms == 500);
}

TEST(hampel_wrapped_marks_suspect) {
    Scripted s;
    s.add(10, 0).add(10, 1).add(10, 2).add(99, 3);
    Hampel<5> h;
    Filtered f = h.filter(s);
    for (int i = 0; i < 3; i++) CHECK(f.read().quality == Quality::OK);
    Reading r = f.read();
    CHECK(r.scalar() == 10 && r.quality == Quality::SUSPECT);
}

TEST(decimate_wrapped) {
    Scripted s;
    s.add(10, 0).add(20, 1).error(ErrorCode::BUS, 2);
    Decimate d(2);
    RateChanged f = d.filter(s);
    Reading a = f.read();
    CHECK(a.error == ErrorCode::NOT_READY && a.t_ms == 0);
    Reading b = f.read();
    CHECK(b.scalar() == 15 && b.t_ms == 1);
    CHECK(f.read().error == ErrorCode::BUS);
}

TEST(resample_wrapped_drains_before_reading) {
    Scripted s;
    s.add(0, 0).add(30, 300);
    Resample rs(100);
    RateChanged f = rs.filter(s);
    CHECK(f.read().t_ms == 0);
    Reading a = f.read();
    CHECK(s.index == 2 && a.t_ms == 100 && near(a.scalar(), 10));
    CHECK(f.read().t_ms == 200);
    CHECK(f.read().t_ms == 300);
    CHECK(s.index == 2);
}

TEST(resample_long_gap_is_lazy) {
    Resample rs(1);
    Sample o;
    rs.update(0, 0);
    while (rs.next(o)) {}
    rs.update(1, 2000000000u);
    CHECK(rs.next(o) && o.t_ms == 1);
    CHECK(sizeof(Resample) < 128);
}

TEST(rate_changer_quality) {
    Scripted s;
    s.add(10, 0, Quality::SUSPECT).add(20, 1).add(30, 2).add(40, 3);
    Decimate d(2);
    RateChanged f = d.filter(s);
    f.read();
    CHECK(f.read().quality == Quality::SUSPECT);
    f.read();
    CHECK(f.read().quality == Quality::OK);
}

TEST(rate_changer_ignores_cached_repeat) {
    Scripted s;
    s.interval = 1;
    s.add(10, 0).add(10, 0).add(20, 1000);
    Decimate d(2);
    RateChanged f = d.filter(s);
    CHECK(f.read().error == ErrorCode::NOT_READY);
    CHECK(f.read().error == ErrorCode::NOT_READY);
    CHECK(f.read().scalar() == 15);
}

TEST(stuck_detector) {
    Scripted s;
    s.add(5, 0).add(5, 1).error(ErrorCode::BUS, 2).add(5, 3).add(6, 4);
    StuckDetector<3> d(s);
    CHECK(d.read().quality == Quality::OK);
    CHECK(d.read().quality == Quality::OK);
    CHECK(d.read().quality == Quality::ERROR);
    CHECK(d.read().quality == Quality::SUSPECT);
    CHECK(d.read().quality == Quality::OK);
}

TEST(stuck_detector_epsilon) {
    Scripted s;
    s.add(5, 0).add((real)5.05, 1);
    StuckDetector<2> d(s, 2, (real)0.1);
    d.read();
    CHECK(d.read().quality == Quality::SUSPECT);
    CHECK_THROWS(StuckDetector<2>(s, 1));
    CHECK_THROWS(StuckDetector<2>(s, 2, -1));
}

TEST(stuck_detector_ignores_cached_repeat) {
    Scripted s;
    s.interval = 1;
    s.add(5, 0).add(5, 0);
    StuckDetector<2> d(s);
    d.read();
    CHECK(d.read().quality == Quality::OK);
}

TEST(redundant_strategies) {
    g_now = 0;
    Knob a, b, c;
    a.value = 1;
    b.value = 2;
    c.value = 6;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantSensor<3> median(s, options());
    CHECK(median.read().scalar() == 2);
    RedundantOptions o = options();
    o.strategy = Strategy::MEAN;
    RedundantSensor<3> mean(s, o);
    CHECK(mean.read().scalar() == 3);
    real w[] = {2, 1, 1};
    o.strategy = Strategy::WEIGHTED;
    o.weights = w;
    RedundantSensor<3> weighted(s, o);
    CHECK(near(weighted.read().scalar(), 2.5));
}

TEST(redundant_arguments) {
    Knob a, b;
    ScalarSource* s[] = {&a, &b};
    RedundantOptions o = options();
    o.strategy = Strategy::WEIGHTED;
    CHECK_THROWS(RedundantSensor<2>(s, o));
    real w[] = {1, 0};
    o.weights = w;
    CHECK_THROWS(RedundantSensor<2>(s, o));
    CHECK_THROWS(RedundantSensor<2>(s, options(-1)));
    o = options();
    o.fail_after = 0;
    CHECK_THROWS(RedundantSensor<2>(s, o));
    o = options();
    o.stale_after = -1;
    CHECK_THROWS(RedundantSensor<2>(s, o));
    b.quantity = Q::PRESSURE;
    CHECK_THROWS(RedundantSensor<2>(s, options()));
    a.quantity = b.quantity = Q::CO2;
    b.ch = "equivalent";
    CHECK_THROWS(RedundantSensor<2>(s, options()));
}

TEST(redundant_excludes_and_readmits) {
    g_now = 0;
    Knob a, b, c;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantSensor<3> r(s, options(1));
    c.code = ErrorCode::BUS;
    r.read();
    CHECK(r.health(2).state == H::SUSPECT);
    r.read();
    r.read();
    CHECK(r.health(2).state == H::EXCLUDED && r.health(2).last_error == ErrorCode::BUS);
    c.code = ErrorCode::NONE;
    r.read();
    r.read();
    CHECK(r.health(2).state == H::EXCLUDED);
    r.read();
    CHECK(r.health(2).state == H::OK);
}

TEST(redundant_outlier) {
    g_now = 0;
    Knob a, b, c;
    c.value = 30;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantOptions o = options(1);
    o.strategy = Strategy::MEAN;
    RedundantSensor<3> r(s, o);
    CHECK(r.read().scalar() == 20);
    CHECK(r.health(2).bad == 1);
}

TEST(redundant_excluded_must_agree_to_recover) {
    g_now = 0;
    Knob a, b, c;
    c.value = 30;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantSensor<3> r(s, options(1));
    for (int i = 0; i < 10; i++) r.read();
    CHECK(r.health(2).state == H::EXCLUDED);
    c.value = 20;
    for (int i = 0; i < 3; i++) r.read();
    CHECK(r.health(2).state == H::OK);
}

TEST(redundant_recovers_after_common_outage) {
    g_now = 0;
    Knob a, b, c;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantSensor<3> r(s, options(1));
    a.code = b.code = c.code = ErrorCode::BUS;
    for (int i = 0; i < 3; i++) r.read();
    a.code = ErrorCode::NONE;
    for (int i = 0; i < 3; i++) r.read();
    CHECK(r.health(0).state == H::OK);
    CHECK(r.health(1).state == H::EXCLUDED);
    b.code = c.code = ErrorCode::NONE;
    for (int i = 0; i < 3; i++) r.read();
    CHECK(r.health(1).state == H::OK && r.health(2).state == H::OK);
}

TEST(redundant_single_source_recovers) {
    g_now = 0;
    Knob a;
    ScalarSource* s[] = {&a};
    RedundantSensor<1> r(s, options(1));
    a.code = ErrorCode::BUS;
    for (int i = 0; i < 3; i++) r.read();
    a.code = ErrorCode::NONE;
    for (int i = 0; i < 3; i++) r.read();
    CHECK(r.read().quality == Quality::OK);
}

TEST(redundant_broken_source_is_not_readmitted_alone) {
    g_now = 0;
    Knob a, b, c;
    c.value = 30;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantSensor<3> r(s, options(1));
    for (int i = 0; i < 4; i++) r.read();
    a.code = b.code = ErrorCode::BUS;
    for (int i = 0; i < 10; i++) r.read();
    CHECK(r.health(2).state == H::EXCLUDED);
    CHECK(r.read().error == ErrorCode::NOT_READY);
}

TEST(redundant_disagreeing_majority_recovers) {
    g_now = 0;
    Knob a, b, c;
    c.value = 30;
    ScalarSource* s[] = {&a, &b, &c};
    RedundantSensor<3> r(s, options(1));
    for (int i = 0; i < 3; i++) r.read();
    a.value = b.value = 50;  // c is out; a and b now move together and c stays wrong
    a.code = b.code = ErrorCode::BUS;
    for (int i = 0; i < 3; i++) r.read();
    a.code = b.code = ErrorCode::NONE;
    for (int i = 0; i < 3; i++) r.read();
    CHECK(r.health(0).state == H::OK && r.health(1).state == H::OK);
    CHECK(r.health(2).state == H::EXCLUDED);
}

TEST(redundant_two_disagree) {
    g_now = 0;
    Knob a, b;
    b.value = 30;
    ScalarSource* s[] = {&a, &b};
    RedundantSensor<2> r(s, options(1));
    CHECK(r.read().quality == Quality::SUSPECT);
    RedundantSensor<2> unchecked(s, options());
    CHECK(unchecked.read().quality == Quality::OK);
}

TEST(redundant_stale) {
    Scripted a, b;
    a.add(10, 0);
    b.add(20, 5000);
    ScalarSource* s[] = {&a, &b};
    g_now = 5500;
    RedundantOptions o = options();
    o.stale_after = 1;
    RedundantSensor<2> r(s, o);
    CHECK(r.read().scalar() == 20);
}

TEST(redundant_oldest_time) {
    Scripted a, b;
    a.add(10, UINT32_MAX - 5);
    b.add(20, 10);
    ScalarSource* s[] = {&a, &b};
    g_now = 20;
    RedundantSensor<2> r(s, options());
    CHECK(r.read().t_ms == UINT32_MAX - 5);
}

TEST(derived) {
    Knob a, b;
    a.value = 3;
    b.value = 4;
    ScalarSource* in[] = {&a, &b};
    DerivedSensor<2> d([](const real(&v)[2]) { return v[0] * v[1]; }, in, Q::POWER);
    Reading r = d.read();
    CHECK(r.scalar() == 12 && r.quantity == Q::POWER);
}

TEST(derived_errors) {
    Knob a, b;
    ScalarSource* in[] = {&a, &b};
    DerivedSensor<2> nan([](const real(&)[2]) { return (real)NAN; }, in, Q::POWER);
    CHECK(nan.read().error == ErrorCode::RANGE);
    DerivedSensor<2> thrower([](const real(&)[2]) -> real { throw 1; }, in, Q::POWER);
    CHECK(thrower.read().error == ErrorCode::RANGE);
    b.code = ErrorCode::TIMEOUT;
    CHECK(nan.read().error == ErrorCode::TIMEOUT);
}

TEST(derived_worst_quality_and_oldest_time) {
    Scripted a, b;
    a.add(1, 200, Quality::SUSPECT);
    b.add(2, 100, Quality::STALE);
    ScalarSource* in[] = {&a, &b};
    DerivedSensor<2> d([](const real(&v)[2]) { return v[0] + v[1]; }, in, Q::POWER);
    Reading r = d.read();
    CHECK(r.quality == Quality::STALE && r.t_ms == 100);
}

static void count_call(const Reading&, void* ctx) { ++*static_cast<int*>(ctx); }

TEST(scheduler_independent_periods) {
    g_now = 0;
    Knob a, b;
    int na = 0, nb = 0;
    Scheduler<2> sch(test_clock(), test_sleep());
    sch.add(a, 1, count_call, &na);
    sch.add(b, 2.5, count_call, &nb);
    CHECK(sch.run_once() == 1);
    CHECK(na == 1 && nb == 1);
    g_now = 1000;
    CHECK(sch.run_once() == 1);
    CHECK(na == 2 && nb == 1);
    g_now = 2000;
    CHECK(sch.run_once() == 0.5);
    g_now = 2500;
    sch.run_once();
    CHECK(na == 3 && nb == 2);
}

TEST(scheduler_skips_missed_slots) {
    g_now = 0;
    Knob a;
    int n = 0;
    Scheduler<1> sch(test_clock(), test_sleep());
    sch.add(a, 1, count_call, &n);
    sch.run_once();
    g_now = 3400;
    CHECK(fabs(sch.run_once() - 0.6) < 1e-9);
    CHECK(n == 2);
}

TEST(scheduler_across_wrap) {
    g_now = UINT32_MAX - 499;
    Knob a;
    int n = 0;
    Scheduler<1> sch(test_clock(), test_sleep());
    sch.add(a, 1, count_call, &n);
    sch.run_once();
    g_now += 999;
    sch.run_once();
    CHECK(n == 1);
    g_now += 1;
    sch.run_once();
    CHECK(n == 2);
}

TEST(scheduler_arguments) {
    Knob a;
    Scheduler<1> sch(test_clock(), test_sleep());
    CHECK_THROWS(sch.run_once());
    CHECK_THROWS(sch.add(a, 0, count_call));
    sch.add(a, 1, count_call);
    CHECK_THROWS(sch.add(a, 1, count_call));
}

int main() { return run_tests(); }
