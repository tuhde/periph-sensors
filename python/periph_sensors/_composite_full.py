"""Full-stage composites: RedundantSensor, DerivedSensor, Scheduler. See specs/composite.md."""

from .composite import _period_ms, _sleep_ms
from .errors import ErrorCode
from .model import Quality, Quantity, Reading, ticks_add, ticks_diff, ticks_ms
from .source import ScalarSource

_NAN = float("nan")
_INF = float("inf")


def _oldest(readings):
    t = readings[0].t_ms
    for r in readings:
        if ticks_diff(r.t_ms, t) < 0:
            t = r.t_ms
    return t


def _median(values):
    w = sorted(values)
    mid = len(w) // 2
    return w[mid] if len(w) % 2 else (w[mid - 1] + w[mid]) / 2


class _Combined(ScalarSource):
    def __init__(self, sources):
        self._sources = list(sources)

    def trigger(self):
        for s in self._sources:
            s.trigger()

    def is_ready(self):
        for s in self._sources:
            if not s.is_ready():
                return False
        return True

    def min_interval(self):
        # The slowest input: once it has passed, every input measures again.
        return max([s.min_interval() for s in self._sources] or [0.0])

    def close(self):
        for s in self._sources:
            s.close()


class RedundantSensor(_Combined):
    """Fuse several ScalarSources of one quantity and exclude the ones that keep failing.

    Args:
        sources: ScalarSources of the same quantity.
        strategy: "median", "mean" or "weighted".
        weights: one positive weight per source, for "weighted".
        max_deviation: outlier threshold in the quantity's unit, or None.
        fail_after: consecutive bad reads before a source is excluded.
        recover_after: consecutive good reads before it is readmitted.
        stale_after: largest accepted age of a reading in seconds, or None.
        clock: callable returning ms in the domain of the readings' t_ms; used for the age.
    """

    def __init__(self, sources, strategy="median", weights=None, max_deviation=None,
                 fail_after=3, recover_after=3, stale_after=None, clock=ticks_ms):
        _Combined.__init__(self, sources)
        if not self._sources:
            raise ValueError("at least one source is required")
        pairs = [s.quantities()[0] for s in self._sources]
        self._quantity = pairs[0][0]
        for q, _ in pairs:
            if q != self._quantity:
                raise ValueError("all sources must deliver the same quantity")
        channels = [c for _, c in pairs]
        if self._quantity == Quantity.CO2 and "equivalent" in channels:
            if channels.count("equivalent") != len(channels):
                raise ValueError("equivalent CO2 cannot be mixed with other CO2 channels")
        if strategy not in ("median", "mean", "weighted"):
            raise ValueError("strategy must be median, mean or weighted")
        n = len(self._sources)
        if strategy == "weighted":
            if weights is None or len(weights) != n or not all(w > 0 for w in weights):
                raise ValueError("weighted needs one positive weight per source")
        if max_deviation is not None and not max_deviation >= 0:
            raise ValueError("max_deviation must be >= 0")
        for v in (fail_after, recover_after):
            if not isinstance(v, int) or v < 1:
                raise ValueError("fail_after and recover_after must be integers >= 1")
        if stale_after is not None and not stale_after >= 0:
            raise ValueError("stale_after must be >= 0")
        self._strategy = strategy
        self._weights = list(weights) if weights is not None else None
        self._max_dev = max_deviation
        self._fail_after = fail_after
        self._recover_after = recover_after
        self._stale_after = stale_after
        self._clock = clock
        self._bad = [0] * n
        self._good = [0] * n
        self._excluded = [False] * n
        self._last_error = [None] * n
        self._disagreed = [False] * n

    def quantities(self):
        return [(self._quantity, "")]

    def _is_candidate(self, r, now):
        if r.quality != Quality.OK and r.quality != Quality.SUSPECT:
            return False
        v = r.value
        if v != v or v == _INF or v == -_INF:
            return False
        return self._stale_after is None or ticks_diff(now, r.t_ms) <= self._stale_after * 1000

    def _fuse(self, readings, used):
        values = [readings[i].value for i in used]
        if self._strategy == "median":
            return _median(values)
        if self._strategy == "mean":
            return sum(values) / len(values)
        total = 0.0
        weight = 0.0
        for i in used:
            total += self._weights[i] * readings[i].value
            weight += self._weights[i]
        return total / weight

    def _recovery_reference(self, readings, cand):
        """Value to judge excluded sources by while all sources are excluded, or None."""
        trusted = [r.value for i, r in enumerate(readings) if cand[i] and not self._disagreed[i]]
        if trusted:
            return _median(trusted)
        values = [r.value for i, r in enumerate(readings) if cand[i]]
        if values:
            m = _median(values)
            agreeing = len([v for v in values if abs(v - m) <= self._max_dev])
            if 2 * agreeing > len(readings):
                return m
        return None

    def read(self):
        readings = [s.read() for s in self._sources]
        now = self._clock()
        n = len(readings)
        cand = [self._is_candidate(r, now) for r in readings]
        active = [i for i in range(n) if cand[i] and not self._excluded[i]]
        outliers = []
        if self._max_dev is not None and len(active) >= 3:
            m = _median([readings[i].value for i in active])
            outliers = [i for i in active if abs(readings[i].value - m) > self._max_dev]
        used = [i for i in active if i not in outliers]
        value = self._fuse(readings, used) if used else None
        reference = value
        trusted_only = False
        if self._max_dev is not None and all(self._excluded):
            reference = self._recovery_reference(readings, cand)
            trusted_only = any(cand[i] and not self._disagreed[i] for i in range(n))

        for i in range(n):
            if readings[i].error is not None:
                self._last_error[i] = readings[i].error
            if not self._excluded[i]:
                good = i in used
            else:
                good = cand[i] and (self._max_dev is None or (
                    reference is not None and abs(readings[i].value - reference) <= self._max_dev
                    and not (trusted_only and self._disagreed[i])))
            if good:
                self._disagreed[i] = False
                self._bad[i] = 0
                self._good[i] += 1
                if self._excluded[i] and self._good[i] >= self._recover_after:
                    self._excluded[i] = False
            else:
                if cand[i] and (i in outliers or (self._excluded[i] and value is not None)):
                    self._disagreed[i] = True
                self._good[i] = 0
                self._bad[i] += 1
                if self._bad[i] >= self._fail_after:
                    self._excluded[i] = True

        if value is None:
            return Reading(_NAN, self._quantity, now, quality=Quality.ERROR,
                           error=ErrorCode.NOT_READY)
        quality = Quality.OK
        if (self._max_dev is not None and len(used) == 2
                and abs(readings[used[0]].value - readings[used[1]].value) > self._max_dev):
            quality = Quality.SUSPECT
        return Reading(value, self._quantity, _oldest([readings[i] for i in used]),
                       quality=quality)

    def health(self):
        """Per source, a dict with state (OK, SUSPECT, EXCLUDED), bad, good and last_error."""
        out = []
        for i in range(len(self._sources)):
            state = "EXCLUDED" if self._excluded[i] else "SUSPECT" if self._bad[i] else "OK"
            out.append({"state": state, "bad": self._bad[i], "good": self._good[i],
                        "last_error": self._last_error[i]})
        return out


class DerivedSensor(_Combined):
    """A ScalarSource computed as fn(*values) from other ScalarSources.

    Args:
        fn: called with one float per input, in order.
        inputs: ScalarSources, at least one.
        quantity: Quantity of the result.
        channel: channel of the result.
    """

    def __init__(self, fn, inputs, quantity, channel=""):
        _Combined.__init__(self, inputs)
        if not self._sources:
            raise ValueError("at least one input is required")
        self._fn = fn
        self._quantity = quantity
        self._channel = channel

    def quantities(self):
        return [(self._quantity, self._channel)]

    def read(self):
        readings = [s.read() for s in self._sources]
        t = _oldest(readings)
        for r in readings:
            if r.quality == Quality.ERROR:
                return Reading(_NAN, self._quantity, t, self._channel, Quality.ERROR,
                               error=r.error)
        try:
            value = self._fn(*[r.value for r in readings])
            ok = value == value
        except Exception:
            ok = False
        if not ok:
            return Reading(_NAN, self._quantity, t, self._channel, Quality.ERROR,
                           error=ErrorCode.RANGE)
        return Reading(value, self._quantity, t, self._channel,
                       max([r.quality for r in readings]))


class Scheduler:
    """Poll several sources, each at its own drift-free period, without threads.

    Args:
        capacity: number of entries; storage is allocated once.
        clock: callable returning ms in the domain of ticks_ms().
        sleep: callable blocking for an integer number of ms; used by run().
    """

    def __init__(self, capacity=8, clock=ticks_ms, sleep=_sleep_ms):
        if not isinstance(capacity, int) or capacity < 1:
            raise ValueError("capacity must be an integer >= 1")
        self._clock = clock
        self._sleep = sleep
        self._size = 0
        self._sources = [None] * capacity
        self._callbacks = [None] * capacity
        self._periods = [0] * capacity
        self._due = [None] * capacity

    def add(self, source, period_s, callback):
        """Call callback(reading) for every reading of source, once per period."""
        if not period_s > 0:
            raise ValueError("period_s must be > 0")
        if self._size == len(self._sources):
            raise ValueError("scheduler is full")
        i = self._size
        self._sources[i] = source
        self._callbacks[i] = callback
        self._periods[i] = _period_ms(max(period_s, source.min_interval()))
        self._size += 1

    def run_once(self):
        """Acquire every source that is due; return the seconds until the next one is."""
        if not self._size:
            raise ValueError("no sources added")
        for i in range(self._size):
            now = self._clock()
            p = self._periods[i]
            if self._due[i] is None:
                self._due[i] = now
            late = ticks_diff(now, self._due[i])
            if late < 0:
                continue
            slot = ticks_add(self._due[i], (late // p) * p)
            self._due[i] = ticks_add(slot, p)
            r = self._sources[i].read()
            for reading in (r if isinstance(r, list) else [r]):
                self._callbacks[i](reading)
        now = self._clock()
        wait = min([ticks_diff(self._due[i], now) for i in range(self._size)])
        return max(0, wait) / 1000

    def run(self):
        """Run forever, sleeping between acquisitions."""
        while True:
            ms = int(self.run_once() * 1000 + 0.5)
            if ms:
                self._sleep(ms)
