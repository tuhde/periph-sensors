"""Three redundant temperature sensors, one of which fails. Needs no hardware.

StandInDriver answers like the BME280, SHT31 and AHT20 drivers, so the chip of the third
sensor can be swapped by changing the one line marked below. With chips attached, construct
each source on its periph connection instead of passing driver=.
"""

from periph_sensors import Poller, Quality, Quantity, RedundantSensor, celsius
from periph_sensors.adapters import environmental, humidity

THIRD = environmental.Aht20Source  # or environmental.Bme280Source, or humidity.Sht31Source


class StandInDriver:
    def __init__(self, temperature_c, fails_after=None):
        self._t = temperature_c
        self._left = fails_after

    def temperature(self):                  # BME280
        if self._left is not None:
            if self._left == 0:
                raise OSError(5)
            self._left -= 1
        return self._t

    def humidity(self):                     # BME280
        return 45.0

    def pressure(self):                     # BME280, hPa
        return 1013.25

    def read(self):
        return _Result(self.temperature())


class _Result:
    # SHT31's read() returns a tuple and AHT20's a dict; this can be indexed as either.
    def __init__(self, t):
        self._values = {0: t, 1: 45.0, "temperature_c": t, "humidity_pct": 45.0}

    def __getitem__(self, key):
        return self._values[key]


# --- Three sources, one quantity ---------------------------------------------------------
# Different chips with different driver APIs and units all deliver TEMPERATURE in kelvin,
# so they can be fused directly. The third one stops answering after four measurements.
# The clock advances one second per cycle, so that the AHT20's 1 s minimum interval
# passes without the demo having to wait for it.
now = [0]


def clock():
    return now[0]


def sleep(ms):
    now[0] += ms


sources = [
    environmental.Bme280Source(driver=StandInDriver(21.3), clock=clock),   # Wrap a BME280 driver, (driver, clock)
    humidity.Sht31Source(driver=StandInDriver(21.6), clock=clock),         # Wrap an SHT31 driver, (driver, clock)
    THIRD(driver=StandInDriver(21.4, fails_after=4), clock=clock),         # Wrap the third driver, (driver, clock)
]
room = RedundantSensor(                                  # Fuse the channels, (sources, strategy, ...) → ScalarSource
    [s.channel(Quantity.TEMPERATURE) for s in sources],  # Select each temperature, (quantity) → ScalarSource
    strategy="median", max_deviation=1.0, fail_after=3, clock=clock)

# --- Watch the failure -------------------------------------------------------------------
# The fused value stays available throughout. The third source turns SUSPECT on its first
# failed read and EXCLUDED on the third in a row; health() says which one needs attention.
poller = Poller(room, period_s=1, clock=clock, sleep=sleep)  # Poll each second, (source, period_s s, clock, sleep)
for cycle in range(1, 9):
    r = next(poller)                                     # Fuse one measurement, () → Reading
    states = [h["state"] for h in room.health()]         # Get per-source health, () → list of dict
    if r.quality == Quality.ERROR:
        print(cycle, r.error, states)
    else:
        print(cycle, "%.2f °C" % celsius(r.value), states)  # Convert for display, (k K) → float °C
