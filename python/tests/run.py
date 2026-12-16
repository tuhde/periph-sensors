"""Host tests. Runs unmodified on CPython and the MicroPython unix port:

    python3 python/tests/run.py
    micropython python/tests/run.py
"""

import json
import os
import sys

HERE = __file__.rsplit("/", 1)[0] if "/" in __file__ else "."
sys.path.insert(0, HERE + "/..")

import periph_sensors as ps  # noqa: E402
from periph_sensors import composite, model  # noqa: E402

E = ps.ErrorCode
T = ps.Quantity.TEMPERATURE
NAN = float("nan")

FILTERS = {
    "ema": lambda p: ps.Ema(**p),
    "median": lambda p: ps.Median(**p),
}
# Vector files of filters that belong to the Full stage (issue #3).
SKIPPED = (
    "deadband", "deadband_fixed", "decimate", "ema_fixed", "hampel", "hysteresis", "mean",
    "mean_fixed", "median_fixed", "rate_limiter", "rate_limiter_fixed", "resample", "stats",
    "trend", "trimmed_mean",
)


def raises(exc, fn, *args, **kwargs):
    try:
        fn(*args, **kwargs)
    except exc:
        return
    raise AssertionError("expected %s" % exc.__name__)


def test_golden_vectors():
    d = HERE + "/../../testvectors/filters"
    seen = 0
    for name in sorted(os.listdir(d)):
        stem = name.rsplit(".", 1)[0]
        with open(d + "/" + name) as f:
            data = json.load(f)
        if stem in SKIPPED:
            continue
        assert stem in FILTERS, "filter not implemented and not skipped: " + stem
        for case in data["cases"]:
            flt = FILTERS[stem](case["params"])
            assert len(case["input"]) == len(case["output"])
            for _ in range(2):  # second pass checks reset()
                for i, o in zip(case["input"], case["output"]):
                    y = flt.update(NAN if i["x"] is None else i["x"], i["t"])
                    want = o["y"]
                    if want is None:
                        assert y != y, (stem, case["name"], i, y)
                    else:
                        assert abs(y - want) <= max(1e-9, 1e-9 * abs(want)), (stem, case["name"], i, y)
                flt.reset()
        seen += 1
    assert seen == len(FILTERS)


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
