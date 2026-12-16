"""Sensor and ScalarSource interfaces and the mock source. See specs/source_interface.md."""

from .errors import ErrorCode, from_exception
from .model import Quality, Quantity, Reading, ticks_add, ticks_diff, ticks_ms

_NAN = float("nan")
_VECTORS = (Quantity.ACCELERATION, Quantity.ANGULAR_RATE, Quantity.MAGNETIC_FLUX)


class Sensor:
    """Base class of a device that delivers one or more readings per measurement.

    Subclasses implement quantities() and _measure(t_ms), and override
    min_interval() if the device restricts its measurement rate.

    Args:
        clock: callable returning ms in the domain of ticks_ms().
    """

    def __init__(self, clock=ticks_ms):
        self._clock = clock
        self._last = None
        self._last_t = 0

    def quantities(self):
        """List of (quantity, channel) that read() delivers, in order."""
        raise NotImplementedError

    def _measure(self, t_ms):
        """Measure once; return one Reading per entry of quantities(), all at t_ms."""
        raise NotImplementedError

    def read(self):
        """Return a list of Reading. Measurement failures give ERROR readings, not exceptions."""
        now = self._clock()
        if self._last is not None:
            age = ticks_diff(now, self._last_t)
            if 0 <= age < self.min_interval() * 1000:
                return list(self._last)
        try:
            readings = self._measure(now)
        except Exception as e:
            code = from_exception(e)
            readings = [Reading((_NAN, _NAN, _NAN) if q in _VECTORS else _NAN, q, now, c,
                                Quality.ERROR, error=code)
                        for q, c in self.quantities()]
        self._last = readings
        self._last_t = now
        return list(readings)

    def trigger(self):
        """Start a measurement. No-op by default."""

    def is_ready(self):
        """True if read() would not wait."""
        return True

    def min_interval(self):
        """Shortest time between two measurements in seconds; 0 if unrestricted."""
        return 0.0

    def close(self):
        """Release the source. Does not close the connection."""

    def channel(self, quantity, channel=""):
        """Return a source for one (quantity, channel) of this sensor.

        It is a Vector3Source for vector quantities and a ScalarSource otherwise.

        Raises ValueError if the sensor does not provide the pair.
        """
        pairs = list(self.quantities())
        if (quantity, channel) not in pairs:
            raise ValueError("sensor does not provide %s %r" % (quantity, channel))
        if quantity in _VECTORS:
            from ._source_full import _VectorChannel

            return _VectorChannel(self, pairs.index((quantity, channel)))
        return _Channel(self, pairs.index((quantity, channel)))


class ScalarSource:
    """Interface of a source whose read() returns a single scalar Reading."""

    def quantities(self):
        """A one-element list with this source's (quantity, channel)."""
        raise NotImplementedError

    def read(self):
        """Return one Reading."""
        raise NotImplementedError

    def trigger(self):
        """Start a measurement. No-op by default."""

    def is_ready(self):
        """True if read() would not wait."""
        return True

    def min_interval(self):
        """Shortest time between two measurements in seconds; 0 if unrestricted."""
        return 0.0

    def close(self):
        """Release the source. Does not close the connection."""


class _Channel(ScalarSource):
    def __init__(self, sensor, index):
        self._sensor = sensor
        self._index = index

    def quantities(self):
        return [self._sensor.quantities()[self._index]]

    def read(self):
        return self._sensor.read()[self._index]

    def trigger(self):
        self._sensor.trigger()

    def is_ready(self):
        return self._sensor.is_ready()

    def min_interval(self):
        return self._sensor.min_interval()

    def close(self):
        self._sensor.close()


class MockSource(ScalarSource):
    """A ScalarSource that replays given values, with a caller-controlled clock.

    Args:
        quantity: a Quantity constant.
        values: floats and ErrorCode constants, returned in order. After the last
            one, every read() returns ERROR / NOT_READY.
        channel: channel name of the readings.
    """

    def __init__(self, quantity, values, channel=""):
        self._quantity = quantity
        self._channel = channel
        self._values = list(values)
        self._index = 0
        self._now = 0

    def now(self):
        """Current clock value in ms."""
        return self._now

    def advance(self, ms):
        """Move the clock forward by ms (integer >= 0)."""
        if not isinstance(ms, int) or ms < 0:
            raise ValueError("ms must be an integer >= 0")
        self._now = ticks_add(self._now, ms)

    def quantities(self):
        return [(self._quantity, self._channel)]

    def read(self):
        if self._index < len(self._values):
            v = self._values[self._index]
            self._index += 1
        else:
            v = ErrorCode.NOT_READY
        for code in (ErrorCode.NOT_READY, ErrorCode.TIMEOUT, ErrorCode.BUS,
                     ErrorCode.RANGE, ErrorCode.NOT_SUPPORTED):
            if v is code:
                return Reading(_NAN, self._quantity, self._now, self._channel,
                               Quality.ERROR, error=code)
        return Reading(v, self._quantity, self._now, self._channel)
