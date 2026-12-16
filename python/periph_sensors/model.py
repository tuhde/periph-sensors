"""Quantities, readings, quality flags, time helpers and display unit helpers.

See specs/data_model.md. Runs on MicroPython, CircuitPython and CPython.
"""

import sys
import time


class Quantity:
    """Physical quantities. Values are always in the SI unit given here."""

    TEMPERATURE = "TEMPERATURE"  # K
    HUMIDITY_REL = "HUMIDITY_REL"  # ratio 0..1
    PRESSURE = "PRESSURE"  # Pa
    ILLUMINANCE = "ILLUMINANCE"  # lx
    IRRADIANCE = "IRRADIANCE"  # W/m^2
    ACCELERATION = "ACCELERATION"  # m/s^2, vector
    ANGULAR_RATE = "ANGULAR_RATE"  # rad/s, vector
    MAGNETIC_FLUX = "MAGNETIC_FLUX"  # T, vector
    DISTANCE = "DISTANCE"  # m
    VOLTAGE = "VOLTAGE"  # V
    CURRENT = "CURRENT"  # A
    POWER = "POWER"  # W
    ENERGY = "ENERGY"  # J
    CO2 = "CO2"  # mol/mol
    TVOC = "TVOC"  # mol/mol
    TVOC_MASS = "TVOC_MASS"  # kg/m^3
    PM_MASS = "PM_MASS"  # kg/m^3
    CHARGE_STATE = "CHARGE_STATE"  # ratio 0..1


class Quality:
    """Quality of a reading, ordered from best to worst, so max() is "worst of"."""

    OK = 0
    SUSPECT = 1
    STALE = 2
    ERROR = 3


class Reading:
    """One measured value.

    Args:
        value: float in the quantity's SI unit; NaN when quality is ERROR.
        quantity: a Quantity constant.
        t_ms: integer monotonic milliseconds at acquisition (may wrap).
        channel: distinguishes several values of one quantity; "" is primary.
        quality: a Quality constant.
        t_wall: Unix time in seconds, or None.
        uncertainty: 1 sigma in the unit of value, or None.
        error: an ErrorCode constant when quality is ERROR, else None.
    """

    def __init__(self, value, quantity, t_ms, channel="", quality=Quality.OK,
                 t_wall=None, uncertainty=None, error=None):
        self.value = value
        self.quantity = quantity
        self.channel = channel
        self.t_ms = t_ms
        self.t_wall = t_wall
        self.quality = quality
        self.uncertainty = uncertainty
        self.error = error

    def __repr__(self):
        return "Reading(%r, %s, t_ms=%d, channel=%r, quality=%d, error=%s)" % (
            self.value, self.quantity, self.t_ms, self.channel, self.quality, self.error)


def _make_ticks(period):
    """Return (ticks_add, ticks_diff) for a power-of-two period, or for no wrap if None."""
    if period is None:
        return (lambda t, ms: t + ms), (lambda a, b: a - b)
    mask = period - 1
    half = period // 2

    def add(t, ms):
        return (t + ms) & mask

    def diff(a, b):
        return ((a - b + half) & mask) - half

    return add, diff


if sys.implementation.name == "micropython":
    ticks_ms = time.ticks_ms
    ticks_add = time.ticks_add
    ticks_diff = time.ticks_diff
elif sys.implementation.name == "circuitpython":
    import supervisor

    ticks_ms = supervisor.ticks_ms
    ticks_add, ticks_diff = _make_ticks(1 << 29)
else:
    def ticks_ms():
        """Current monotonic time in ms."""
        return time.monotonic_ns() // 1000000

    ticks_add, ticks_diff = _make_ticks(None)


def celsius(k):
    """Kelvin to degrees Celsius, for display."""
    return k - 273.15


def kelvin(c):
    """Degrees Celsius to kelvin."""
    return c + 273.15


def percent(ratio):
    """Ratio to percent, for display."""
    return ratio * 100


def hectopascal(pa):
    """Pascal to hectopascal, for display."""
    return pa / 100


def ppm(ratio):
    """Ratio to parts per million, for display."""
    return ratio * 1e6


def ppb(ratio):
    """Ratio to parts per billion, for display."""
    return ratio * 1e9


def ug_per_m3(kg_m3):
    """kg/m^3 to micrograms per m^3, for display."""
    return kg_m3 * 1e9
