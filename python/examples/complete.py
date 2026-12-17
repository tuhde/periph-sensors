"""Tour of an adapter source: channels, readings, filters, errors. Needs no hardware.

StandInDriver answers like periph's INA219 driver and is passed as driver=. With a chip
attached, pass a periph connection instead: Ina219Source(connection, r_shunt=0.1).
"""

from periph_sensors import Ema, Poller, Quality, Quantity
from periph_sensors.adapters.power import Ina219Source


class StandInDriver:
    def __init__(self):
        self.unplugged = False

    def voltage(self):
        if self.unplugged:
            raise OSError(5)
        return 12.04

    def shunt_voltage(self):
        return 0.0512

    def current(self):
        return 0.512

    def power(self):
        return 6.16


driver = StandInDriver()
src = Ina219Source(driver=driver)                        # Wrap a driver, (connection=None, driver=None, clock, **driver_args)
# Without driver=, the source imports and constructs INA219Minimal on the given connection.

pairs = src.quantities()                                 # List what read() delivers, () → list of (quantity, channel)
# The order is fixed and is also the order of the readings.
print(pairs)

interval = src.min_interval()                            # Get the shortest measurement interval, () → float s
# 0 means unrestricted: every read() measures.
print("min interval", interval)

ready = src.is_ready()                                   # Check whether read() would wait, () → bool
# The periph adapters measure inside read(), so this is always True.
print("ready", ready)

src.trigger()                                            # Start a measurement, ()
# A no-op for these sources; present so that all sources share one interface.

for r in src.read():                                     # Measure all channels, () → list of Reading
    # All readings of one measurement share t_ms and are in SI units.
    print(r.quantity, repr(r.channel), r.value, r.t_ms)

shunt = src.channel(Quantity.VOLTAGE, "shunt")           # Select one value, (quantity, channel="") → ScalarSource
# Raises ValueError if the source does not provide the pair.
print("shunt voltage", shunt.read().value, "V")

current = Ema(alpha=0.2)(src.channel(Quantity.CURRENT))  # Smooth one channel, (alpha) → ScalarSource
# A filtered channel is itself a ScalarSource.
poller = Poller(current, period_s=0.1)                   # Poll periodically, (source, period_s s, clock=ticks_ms, sleep)
# Slot 0 is acquired at once, later slots every period_s without drift.
for _ in range(3):
    r = next(poller)                                     # Wait for the next slot and read, () → Reading
    # Blocks until the slot is due.
    print("current %.3f A" % r.value)

driver.unplugged = True
r = src.channel(Quantity.VOLTAGE).read()                 # Read while the chip does not answer, () → Reading
# A driver exception does not propagate: the reading has quality ERROR and an error code.
print("failed:", r.quality == Quality.ERROR, r.error)

src.close()                                              # Release the source, ()
# The periph connection stays open; it belongs to the caller.
