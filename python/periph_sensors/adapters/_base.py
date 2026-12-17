"""Shared implementation of the chip sources. See specs/adapters.md.

A chip source is described by _calls, a tuple of (method, args, outputs): the driver method
is called once per measurement and each output (key, quantity, channel, conversion) turns
its result, or result[key], into one Reading.
"""

from ..errors import ErrorCode
from ..model import Quality, Quantity as Q, Reading, ticks_ms
from ..source import _NAN, _VECTORS, Sensor

# Conversions to SI as (scale, offset).
SI = (1, 0)
C = (1, 273.15)
PCT = (0.01, 0)
HPA = (100, 0)
G = (9.80665, 0)
DPS = (0.017453292519943295, 0)
UT = (1e-6, 0)
MM = (0.001, 0)
WH = (3600, 0)
PPM = (1e-6, 0)
PPB = (1e-9, 0)
UGM3 = (1e-9, 0)
MGM3 = (1e-6, 0)


def call(method, quantity, conv, channel="", key=None, args=()):
    """A driver call that yields a single reading."""
    return (method, args, ((key, quantity, channel, conv),))


def _load(path, name):
    return getattr(__import__("periph.chips." + path, None, None, (name,)), name)


def error_reading(quantity, channel, t_ms, code):
    value = (_NAN, _NAN, _NAN) if quantity in _VECTORS else _NAN
    return Reading(value, quantity, t_ms, channel, Quality.ERROR, error=code)


def to_reading(raw, quantity, channel, conv, t_ms):
    scale, offset = conv
    if quantity in _VECTORS:
        for a in raw if raw is not None else (None,):
            if a is None or a != a:
                return error_reading(quantity, channel, t_ms, ErrorCode.RANGE)
        value = (raw[0] * scale + offset, raw[1] * scale + offset, raw[2] * scale + offset)
    elif raw is None or raw != raw:
        return error_reading(quantity, channel, t_ms, ErrorCode.RANGE)
    else:
        value = raw * scale + offset
    return Reading(value, quantity, t_ms, channel)


class ChipSource(Sensor):
    """Base class of the chip sources.

    Args:
        connection: periph connection; the chip's driver is constructed on it.
        driver: an existing driver object to wrap instead of a connection.
        clock: callable returning ms in the domain of ticks_ms().
        driver_args: passed unchanged to the driver's constructor.

    Raises:
        ValueError: unless exactly one of connection and driver is given, or if
            driver_args are combined with driver.
    """

    _path = ""      # module below periph.chips
    _driver = ""    # driver class in that module
    _calls = ()
    _interval = 0.0

    def __init__(self, connection=None, driver=None, clock=ticks_ms, **driver_args):
        if (connection is None) == (driver is None):
            raise ValueError("pass either a connection or driver=")
        if driver is None:
            driver = _load(self._path, self._driver)(connection, **driver_args)
        elif driver_args:
            raise ValueError("driver arguments cannot be combined with driver=")
        Sensor.__init__(self, clock)
        self.driver = driver

    def quantities(self):
        return [(q, c) for _, _, outputs in self._calls for _, q, c, _ in outputs]

    def min_interval(self):
        return self._interval

    def _convert(self, outputs, result, t_ms):
        return [to_reading(result if key is None else result[key], q, c, conv, t_ms)
                for key, q, c, conv in outputs]

    def _measure(self, t_ms):
        readings = []
        for method, args, outputs in self._calls:
            readings.extend(self._convert(outputs, getattr(self.driver, method)(*args), t_ms))
        return readings
