"""Host tests. Runs unmodified on CPython and the MicroPython unix port:

    python3 python/tests/run.py
    micropython python/tests/run.py
"""

import json
import os
import sys

HERE = __file__.rsplit("/", 1)[0] if "/" in __file__ else "."
sys.path.insert(0, HERE + "/..")
sys.path.insert(1, HERE)

import periph_sensors as ps  # noqa: E402
from periph_sensors import composite, model  # noqa: E402

E = ps.ErrorCode
T = ps.Quantity.TEMPERATURE
NAN = float("nan")

FILTERS = {
    "deadband": lambda p: ps.Deadband(**p),
    "deadband_fixed": lambda p: ps.DeadbandFixed(**p),
    "decimate": lambda p: ps.Decimate(**p),
    "ema": lambda p: ps.Ema(**p),
    "ema_fixed": lambda p: ps.EmaFixed(**p),
    "hampel": lambda p: ps.Hampel(**p),
    "hysteresis": lambda p: ps.Hysteresis(**p),
    "mean": lambda p: ps.Mean(**p),
    "mean_fixed": lambda p: ps.MeanFixed(**p),
    "median": lambda p: ps.Median(**p),
    "median_fixed": lambda p: ps.MedianFixed(**p),
    "rate_limiter": lambda p: ps.RateLimiter(**p),
    "rate_limiter_fixed": lambda p: ps.RateLimiterFixed(**p),
    "resample": lambda p: ps.Resample(**p),
    "stats": lambda p: ps.Stats(**p),
    "trend": lambda p: ps.Trend(**p),
    "trimmed_mean": lambda p: ps.TrimmedMean(**p),
}


def raises(exc, fn, *args, **kwargs):
    try:
        fn(*args, **kwargs)
    except exc:
        return
    raise AssertionError("expected %s" % exc.__name__)


def check_value(got, want, exact, where):
    if want is None:
        assert got != got, where
    elif exact:
        assert isinstance(got, int) and got == want, (where, got)
    else:
        assert abs(got - want) <= max(1e-9, 1e-9 * abs(want)), (where, got)


def test_golden_vectors():
    d = HERE + "/../../testvectors/filters"
    seen = 0
    for name in sorted(os.listdir(d)):
        stem = name.rsplit(".", 1)[0]
        assert stem in FILTERS, "filter not implemented: " + stem
        with open(d + "/" + name) as f:
            data = json.load(f)
        exact = data["arithmetic"] == "fixed"
        for case in data["cases"]:
            flt = FILTERS[stem](case["params"])
            assert len(case["input"]) == len(case["output"])
            for _ in range(2):  # second pass checks reset()
                for i, o in zip(case["input"], case["output"]):
                    y = flt.update(NAN if i["x"] is None else i["x"], i["t"])
                    where = (stem, case["name"], i)
                    if isinstance(o, list):
                        assert [t for t, _ in y] == [e["t"] for e in o], (where, y)
                        for (_, got), e in zip(y, o):
                            check_value(got, e["y"], False, where)
                        continue
                    check_value(y, o["y"], exact, where)
                    if o["y"] is not None:
                        assert flt.suspect == o["suspect"], where
                    if "count" in o:
                        assert flt.count == o["count"], where
                        for k in ("mean", "variance", "min", "max"):
                            check_value(getattr(flt, k), o[k], False, (where, k))
                flt.reset()
        seen += 1
    assert seen == len(FILTERS) == 17


def test_filter_parameters():
    for a in (0, -0.1, 1.1, NAN):
        raises(ValueError, ps.Ema, a)
    for n in (0, -1, 2.5):
        raises(ValueError, ps.Median, n)


def test_filter_call_and_method():
    for wrap in (lambda f, s: f(s), lambda f, s: f.filter(s)):
        src = wrap(ps.Ema(0.5), ps.MockSource(T, [1.0, 3.0]))
        assert [src.read().value, src.read().value] == [1.0, 2.0]


def test_wrapped_error_and_nan_leave_state():
    src = ps.Ema(0.5)(ps.MockSource(T, [1.0, E.BUS, NAN, 3.0]))
    assert src.read().value == 1.0
    assert src.read().error is E.BUS
    v = src.read().value
    assert v != v
    assert src.read().value == 2.0


def test_wrapped_keeps_metadata():
    class S(ps.ScalarSource):
        def read(self):
            return ps.Reading(4.0, T, 77, "x", ps.Quality.SUSPECT, 1.5, 0.1)

    r = ps.Ema(0.5)(S()).read()
    assert (r.t_ms, r.channel, r.quality, r.t_wall, r.uncertainty) == (77, "x", 1, 1.5, 0.1)


def test_mock_clock():
    m = ps.MockSource(T, [1.0, 2.0], channel="a")
    assert m.now() == 0 and m.read().t_ms == 0 and m.now() == 0
    m.advance(250)
    r = m.read()
    assert (r.value, r.t_ms, r.channel) == (2.0, 250, "a")
    raises(ValueError, m.advance, -1)
    raises(ValueError, m.advance, 1.5)


def test_mock_exhausted():
    m = ps.MockSource(T, [1.0])
    m.read()
    for _ in range(3):
        r = m.read()
        assert r.quality == ps.Quality.ERROR and r.error is E.NOT_READY and r.value != r.value


class FakeSensor(ps.Sensor):
    def __init__(self, interval=0.0, exc=None):
        self.t = 0
        self.n = 0
        self.interval = interval
        self.exc = exc
        ps.Sensor.__init__(self, clock=lambda: self.t)

    def quantities(self):
        return [(T, ""), (ps.Quantity.PRESSURE, "")]

    def min_interval(self):
        return self.interval

    def _measure(self, t_ms):
        if self.exc:
            raise self.exc
        self.n += 1
        return [ps.Reading(300.0 + self.n, T, t_ms),
                ps.Reading(1e5, ps.Quantity.PRESSURE, t_ms)]


def test_sensor_min_interval():
    s = FakeSensor(interval=1.0)
    first = s.read()
    s.t = 999
    again = s.read()
    assert s.n == 1 and again[0] is first[0] and again[0].t_ms == 0
    s.t = 1000
    assert s.read()[0].t_ms == 1000 and s.n == 2


def test_sensor_unrestricted():
    s = FakeSensor()
    s.read()
    s.read()
    assert s.n == 2


def test_channels_share_measurement():
    s = FakeSensor(interval=1.0)
    a, b = s.channel(T).read(), s.channel(ps.Quantity.PRESSURE).read()
    assert s.n == 1 and a.t_ms == b.t_ms


def test_channel_unknown():
    raises(ValueError, FakeSensor().channel, ps.Quantity.VOLTAGE)
    raises(ValueError, FakeSensor().channel, T, "nope")


def test_filter_ignores_cached_repeat():
    s = FakeSensor(interval=1.0)
    f = ps.Ema(0.5)(s.channel(T))
    assert f.read().value == 301.0
    s.t = 1000
    assert f.read().value == 301.5
    s.t = 1500
    assert f.read().value == 301.5


class Scripted(ps.ScalarSource):
    """Returns a new Reading object per read() for each (value, t_ms) given."""

    def __init__(self, interval, samples):
        self.interval = interval
        self.samples = list(samples)

    def quantities(self):
        return [(T, "")]

    def min_interval(self):
        return self.interval

    def read(self):
        v, t = self.samples.pop(0)
        return ps.Reading(v, T, t)


def test_filter_repeat_is_detected_by_t_ms():
    f = ps.Ema(0.5)(Scripted(1.0, [(1.0, 0), (3.0, 1000), (3.0, 1000), (4.0, 2000)]))
    assert [f.read().value for _ in range(4)] == [1.0, 2.0, 2.0, 3.0]


def test_filter_unrestricted_same_object_is_a_new_sample():
    r = ps.Reading(3.0, T, 0)

    class S(ps.ScalarSource):
        def read(self):
            return r

    flt = ps.Ema(0.5)
    flt.update(1.0, 0)
    f = flt(S())
    assert [f.read().value, f.read().value] == [2.0, 2.5]


def test_sensor_failure_gives_error_readings():
    for exc, code in ((OSError(5), E.BUS), (ValueError("crc"), E.BUS), (RuntimeError(), E.BUS),
                      (OSError(ps.errors.ETIMEDOUT), E.TIMEOUT),
                      (NotImplementedError(), E.NOT_SUPPORTED)):
        rs = FakeSensor(exc=exc).read()
        assert [r.error for r in rs] == [code, code], (exc, rs)
        assert all(r.quality == ps.Quality.ERROR and r.value != r.value for r in rs)
    try:
        t = TimeoutError()
    except NameError:
        return
    assert ps.from_exception(t) is E.TIMEOUT


def test_is_stale():
    r = ps.Reading(1.0, T, 1000)
    assert not ps.is_stale(r, 3000, 2)
    assert ps.is_stale(r, 3001, 2)


def test_unit_helpers():
    def close(a, b):
        assert abs(a - b) <= 1e-9 * max(1, abs(b)), (a, b)

    close(ps.celsius(273.15), 0)
    close(ps.kelvin(0), 273.15)
    close(ps.percent(0.5), 50)
    close(ps.hectopascal(101325), 1013.25)
    close(ps.ppm(4e-4), 400)
    close(ps.ppb(5e-8), 50)
    close(ps.ug_per_m3(1.2e-8), 12)


def test_quality_order():
    Q = ps.Quality
    assert Q.OK < Q.SUSPECT < Q.STALE < Q.ERROR


def test_ticks_wrap():
    add, diff = model._make_ticks(1 << 29)
    top = (1 << 29) - 1
    assert add(top, 1) == 0
    assert diff(5, top - 4) == 10
    assert diff(top - 4, 5) == -10
    assert diff(1 << 28, 0) == -(1 << 28)


class Clock:
    def __init__(self, t=0):
        self.t = t
        self.slept = []

    def now(self):
        return self.t

    def sleep(self, ms):
        assert isinstance(ms, int)
        self.slept.append(ms)
        self.t = composite.ticks_add(self.t, ms)


def poller(source, period, c):
    return ps.Poller(source, period, clock=c.now, sleep=c.sleep)


def test_poller_t0_at_first_next():
    c = Clock()
    p = poller(ps.MockSource(T, [1.0] * 5), 1.0, c)
    c.t = 700
    next(p)
    assert c.t == 700 and c.slept == []
    next(p)
    assert c.t == 1700


def test_poller_no_drift():
    c = Clock()
    p = poller(ps.MockSource(T, [1.0] * 5), 1.0, c)
    next(p)
    c.t = 130
    next(p)
    assert c.t == 1000
    c.t = 1999
    next(p)
    assert c.t == 2000 and c.slept == [870, 1]


def test_poller_spec_example():
    c = Clock()
    p = poller(ps.MockSource(T, [1.0] * 5), 1.0, c)
    next(p)
    c.t = 3400
    next(p)
    assert c.t == 3400 and c.slept == []
    next(p)
    assert c.t == 4000 and c.slept == [600]


def test_poller_one_per_slot():
    c = Clock()
    p = poller(ps.MockSource(T, [1.0] * 5), 1.0, c)
    next(p)
    c.t = 1000
    next(p)
    assert c.slept == []
    next(p)
    assert c.slept == [1000]


def test_poller_sensor_yields_all():
    c = Clock()
    s = FakeSensor()
    p = poller(s, 1.0, c)
    assert next(p).quantity == T
    c.t = 5500
    assert next(p).quantity == ps.Quantity.PRESSURE
    assert s.n == 1


def test_poller_period():
    for period, interval, want in ((0.5, 2.0, 2000), (1.001, 0, 1001), (0.0015, 0, 2),
                                   (0.0001, 0, 1), (0.1, 0, 100)):
        assert poller(FakeSensor(interval), period, Clock())._p == want, (period, interval)


def test_poller_long_period():
    for s_ in (999, 1000, 3600):
        assert poller(FakeSensor(), s_, Clock())._p == s_ * 1000, s_
        assert poller(FakeSensor(s_), 1.0, Clock())._p == s_ * 1000, s_


def test_poller_bad_period():
    for v in (0, -1, NAN):
        raises(ValueError, ps.Poller, FakeSensor(), v)


def test_poller_across_wrap():
    saved = composite.ticks_add, composite.ticks_diff
    composite.ticks_add, composite.ticks_diff = model._make_ticks(1 << 29)
    try:
        c = Clock((1 << 29) - 1500)
        p = poller(ps.MockSource(T, [1.0] * 5), 1.0, c)
        for _ in range(4):
            next(p)
        assert c.slept == [1000, 1000, 1000] and c.t == 1500
    finally:
        composite.ticks_add, composite.ticks_diff = saved


def test_full_parameters():
    bad = (
        (ps.Mean, (0,)), (ps.TrimmedMean, (5, -1)), (ps.Hampel, (5, -1)), (ps.RateLimiter, (-1,)),
        (ps.Deadband, (-1,)), (ps.Hysteresis, (8, 2)), (ps.Decimate, (0,)), (ps.Resample, (0,)),
        (ps.Trend, (0,)), (ps.EmaFixed, (0,)), (ps.EmaFixed, (32769,)), (ps.MeanFixed, (0,)),
        (ps.MedianFixed, (0,)), (ps.RateLimiterFixed, (-1,)), (ps.DeadbandFixed, (-1,)),
    )
    for cls, args in bad:
        raises(ValueError, cls, *args)


def test_hampel_wrapped_marks_suspect():
    s = ps.Hampel(5, min_sigma=0.5)(ps.MockSource(T, [20.0, 20.1, 19.9, 35.0, 20.0]))
    assert [s.read().quality for _ in range(5)] == [0, 0, 0, ps.Quality.SUSPECT, 0]


def test_decimate_wrapped():
    m = ps.MockSource(T, [1.0, E.BUS, 2.0, 6.0])
    s = ps.Decimate(3)(m)
    assert s.read().error is E.NOT_READY
    assert s.read().error is E.BUS
    assert s.read().error is E.NOT_READY
    m.advance(40)
    r = s.read()
    assert (r.value, r.t_ms, r.quality) == (3.0, 40, ps.Quality.OK)


def test_resample_wrapped_drains_before_reading():
    s = ps.Resample(500)(Scripted(0.0, [(0.0, 0), (3.0, 1500), (9.0, 1600)]))
    inner = s._source
    assert (s.read().t_ms, len(inner.samples)) == (0, 2)
    for t, v in ((500, 1.0), (1000, 2.0), (1500, 3.0)):
        r = s.read()
        assert r.t_ms == t and abs(r.value - v) < 1e-9 and len(inner.samples) == 1
    assert s.read().error is E.NOT_READY and inner.samples == []


def test_resample_long_gap_is_lazy():
    f = ps.Resample(1)
    s = f(Scripted(0.0, [(0.0, 0), (1.0, 100000000)]))
    s.read()
    assert s.read().t_ms == 1
    assert s.read().t_ms == 2


def test_rate_changer_quality():
    class S(ps.ScalarSource):
        def __init__(self, qualities):
            self.items = [ps.Reading(1.0, T, i * 500, quality=q) for i, q in enumerate(qualities)]

        def quantities(self):
            return [(T, "")]

        def read(self):
            return self.items.pop(0)

    s = ps.Decimate(2)(S([1, 0, 0, 0]))
    assert [s.read().quality for _ in range(4)] == [3, 1, 3, 0]
    s = ps.Resample(500)(S([0, 1, 0, 0]))
    assert [s.read().quality for _ in range(4)] == [0, 1, 1, 0]


def test_rate_changer_ignores_cached_repeat():
    s = ps.Decimate(2)(Scripted(1.0, [(1.0, 0), (1.0, 0), (3.0, 1000)]))
    assert s.read().error is E.NOT_READY
    assert s.read().error is E.NOT_READY
    assert s.read().value == 2.0


def test_stuck_detector():
    s = ps.StuckDetector(3)(ps.MockSource(T, [5.0, 5.0, E.BUS, 5.0, 6.0]))
    assert [s.read().quality for _ in range(5)] == [0, 0, 3, 1, 0]


def test_stuck_detector_epsilon():
    s = ps.StuckDetector(3, epsilon=0.35)(ps.MockSource(T, [5.0, 5.2, 5.4, 5.5]))
    assert [s.read().quality for _ in range(4)] == [0, 0, 0, 1]


def test_stuck_detector_ignores_cached_repeat():
    s = ps.StuckDetector(2)(Scripted(1.0, [(5.0, 0)] * 4 + [(5.0, 1000)]))
    assert [s.read().quality for _ in range(5)] == [0, 0, 0, 0, 1]


def test_vector_channel():
    class Accel(ps.Sensor):
        fail = False

        def quantities(self):
            return [(ps.Quantity.ACCELERATION, "")]

        def _measure(self, t_ms):
            if self.fail:
                raise OSError(5)
            return [ps.Reading((0.0, 0.0, 9.8), ps.Quantity.ACCELERATION, t_ms)]

    a = Accel()
    c = a.channel(ps.Quantity.ACCELERATION)
    assert isinstance(c, ps.Vector3Source)
    assert c.read().value == (0.0, 0.0, 9.8)
    a.fail = True
    v = c.read().value
    assert len(v) == 3 and all(x != x for x in v)


def test_image_source():
    class Img(ps.ImageSource):
        def width(self):
            return 2

        def height(self):
            return 1

        def read(self):
            return ps.Reading([300.0, 301.0], T, 0)

    i = Img()
    assert (i.width(), i.height(), i.read().value) == (2, 1, [300.0, 301.0])
    assert i.min_interval() == 0


def redundant(columns, **kw):
    return ps.RedundantSensor([ps.MockSource(T, c) for c in columns], clock=lambda: 0, **kw)


def states(r):
    return [h["state"] for h in r.health()]


def test_redundant_strategies():
    cols = [[1.0], [2.0], [6.0]]
    assert redundant(cols).read().value == 2.0
    assert redundant(cols, strategy="mean").read().value == 3.0
    assert redundant(cols, strategy="weighted", weights=[1, 1, 2]).read().value == 3.75


def test_redundant_arguments():
    raises(ValueError, ps.RedundantSensor, [])
    raises(ValueError, ps.RedundantSensor,
           [ps.MockSource(T, []), ps.MockSource(ps.Quantity.PRESSURE, [])])
    raises(ValueError, ps.RedundantSensor,
           [ps.MockSource(ps.Quantity.CO2, []), ps.MockSource(ps.Quantity.CO2, [], "equivalent")])
    raises(ValueError, redundant, [[1.0]], strategy="max")
    raises(ValueError, redundant, [[1.0]], strategy="weighted")


def test_redundant_excludes_and_readmits():
    r = redundant([[20.0] * 9, [20.0] * 9, [E.BUS] * 3 + [20.0] * 6],
                  fail_after=3, recover_after=3)
    r.read()
    assert states(r) == ["OK", "OK", "SUSPECT"]
    r.read()
    r.read()
    assert states(r) == ["OK", "OK", "EXCLUDED"]
    assert r.health()[2]["last_error"] is E.BUS
    r.read()
    r.read()
    assert states(r)[2] == "EXCLUDED"
    r.read()
    assert states(r)[2] == "OK"


def test_redundant_outlier():
    r = redundant([[20.0], [20.2], [80.0]], strategy="mean", max_deviation=1.0)
    assert abs(r.read().value - 20.1) < 1e-9
    assert r.health()[2]["bad"] == 1


def test_redundant_excluded_must_agree_to_recover():
    r = redundant([[20.0] * 6, [20.0] * 6, [80.0] * 6], max_deviation=1.0,
                  fail_after=1, recover_after=1)
    for _ in range(6):
        assert r.read().value == 20.0
        assert states(r)[2] == "EXCLUDED"


def test_redundant_recovers_after_common_outage():
    for dev in (None, 1.0):
        r = redundant([[E.BUS] * 3 + [20.0] * 4] * 3, max_deviation=dev)
        for _ in range(3):
            r.read()
        assert states(r) == ["EXCLUDED"] * 3
        for _ in range(4):
            last = r.read()
        assert (last.quality, last.value) == (ps.Quality.OK, 20.0), dev
        assert states(r) == ["OK"] * 3


def test_redundant_single_source_recovers():
    r = redundant([[E.BUS] * 3 + [20.0] * 4], max_deviation=1.0)
    for _ in range(7):
        last = r.read()
    assert (last.quality, last.value) == (ps.Quality.OK, 20.0)


def test_redundant_recovers_with_one_source_dead():
    r = redundant([[E.BUS] * 3 + [20.0] * 4, [E.BUS] * 7], max_deviation=1.0)
    for _ in range(7):
        last = r.read()
    assert (last.quality, last.value) == (ps.Quality.OK, 20.0)
    assert states(r) == ["OK", "EXCLUDED"]


def test_redundant_broken_source_is_not_readmitted_alone():
    good = [20.0] * 5 + [E.BUS] * 10 + [20.0] * 20
    r = redundant([good, good, [80.0] * 35], max_deviation=1.0)
    for k in range(35):
        x = r.read()
        assert x.quality == ps.Quality.ERROR or x.value == 20.0, (k, x)
        if k >= 2:
            assert states(r)[2] == "EXCLUDED", k
    assert states(r) == ["OK", "OK", "EXCLUDED"]


def test_redundant_disagreeing_majority_recovers():
    r = redundant([[20.0], [20.0], [80.0]], max_deviation=1.0, recover_after=1)
    r._excluded = [True] * 3
    r._disagreed = [True] * 3
    r.read()
    assert states(r)[:2] == ["OK", "OK"] and states(r)[2] == "EXCLUDED"


def test_redundant_disagreeing_without_majority_stays_out():
    r = redundant([[20.0], [50.0], [80.0]], max_deviation=1.0, recover_after=1)
    r._excluded = [True] * 3
    r._disagreed = [True] * 3
    assert r.read().error is E.NOT_READY
    assert states(r) == ["EXCLUDED"] * 3


def test_redundant_two_disagree():
    assert redundant([[20.0], [30.0]], max_deviation=1.0).read().quality == ps.Quality.SUSPECT
    assert redundant([[20.0], [30.0]]).read().quality == ps.Quality.OK


def test_redundant_nothing_to_fuse():
    r = redundant([[E.BUS], [NAN], [float("inf")]]).read()
    assert r.quality == ps.Quality.ERROR and r.error is E.NOT_READY


def test_redundant_stale():
    a, b = ps.MockSource(T, [1.0]), ps.MockSource(T, [3.0])
    b.advance(5000)
    r = ps.RedundantSensor([a, b], stale_after=2, clock=lambda: 5000)
    assert r.read().value == 3.0


def test_redundant_oldest_time():
    a, b = ps.MockSource(T, [1.0]), ps.MockSource(T, [3.0])
    a.advance(700)
    b.advance(300)
    assert ps.RedundantSensor([a, b], clock=lambda: 700).read().t_ms == 300


def derived(fn, *columns):
    return ps.DerivedSensor(fn, [ps.MockSource(T, c) for c in columns], ps.Quantity.POWER)


def test_derived():
    r = derived(lambda a, b: a * b, [3.0], [4.0]).read()
    assert (r.value, r.quantity, r.quality) == (12.0, ps.Quantity.POWER, ps.Quality.OK)


def test_derived_errors():
    assert derived(lambda a, b: a, [1.0], [E.TIMEOUT]).read().error is E.TIMEOUT
    assert derived(lambda a: a / 0, [1.0]).read().error is E.RANGE
    assert derived(lambda a: NAN, [1.0]).read().error is E.RANGE


def test_derived_worst_quality_and_oldest_time():
    class S(ps.ScalarSource):
        def __init__(self, t, q):
            self.r = ps.Reading(1.0, T, t, quality=q)

        def read(self):
            return self.r

    r = ps.DerivedSensor(lambda a, b: a + b, [S(900, ps.Quality.STALE), S(400, 1)], T).read()
    assert (r.quality, r.t_ms) == (ps.Quality.STALE, 400)


def scheduler(c, *periods):
    s = ps.Scheduler(clock=c.now, sleep=c.sleep)
    seen = []
    for k, p in enumerate(periods):
        s.add(ps.MockSource(T, [1.0] * 99), p, lambda r, k=k: seen.append((k, c.t)))
    return s, seen


def test_scheduler_independent_periods():
    c = Clock()
    s, seen = scheduler(c, 1.0, 2.5)
    for _ in range(5):
        c.sleep(int(s.run_once() * 1000 + 0.5))
    assert seen == [(0, 0), (1, 0), (0, 1000), (0, 2000), (1, 2500), (0, 3000)]


def test_scheduler_skips_missed_slots():
    c = Clock()
    s, seen = scheduler(c, 1.0)
    s.run_once()
    c.t = 3400
    assert abs(s.run_once() - 0.6) < 1e-6
    s.run_once()
    assert seen == [(0, 0), (0, 3400)]


def test_scheduler_across_wrap():
    from periph_sensors import _composite_full as cf
    saved = composite.ticks_add, cf.ticks_add, cf.ticks_diff
    add, diff = model._make_ticks(1 << 29)
    composite.ticks_add = cf.ticks_add = add
    cf.ticks_diff = diff
    try:
        c = Clock((1 << 29) - 1500)
        s, seen = scheduler(c, 1.0)
        for _ in range(4):
            c.sleep(int(s.run_once() * 1000 + 0.5))
        assert c.slept == [1000] * 4 and len(seen) == 4
    finally:
        composite.ticks_add, cf.ticks_add, cf.ticks_diff = saved


def test_scheduler_arguments():
    s = ps.Scheduler(capacity=1)
    raises(ValueError, s.run_once)
    raises(ValueError, s.add, FakeSensor(), 0, print)
    s.add(FakeSensor(), 1, print)
    raises(ValueError, s.add, FakeSensor(), 1, print)


from test_adapters import *  # noqa: E402,F401,F403

failed = 0
tests = sorted(k for k in globals() if k.startswith("test_"))
for name in tests:
    try:
        globals()[name]()
        print("PASS", name)
    except Exception as e:
        failed += 1
        print("FAIL", name, repr(e))
print("%d tests, %d failed (%s)" % (len(tests), failed, sys.implementation.name))
sys.exit(1 if failed else 0)
