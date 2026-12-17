"""Smooth a temperature reading once per period. Needs no hardware.

MockSource stands in for a real sensor; complete.py and demo.py show the periph adapters.
"""

from periph_sensors import Ema, MockSource, Poller, Quantity, celsius, kelvin

values = [kelvin(c) for c in (21.0, 21.4, 20.8, 25.0, 21.1)]
src = MockSource(Quantity.TEMPERATURE, values)       # Create mock source, (quantity, values, channel="")
temp = Ema(alpha=0.2)(src)                           # Wrap source in an EMA, (alpha) → ScalarSource
poller = Poller(temp, period_s=0.2)                  # Poll periodically, (source, period_s s, clock=ticks_ms, sleep)

for _ in values:
    r = next(poller)                                 # Wait for the next slot and read, () → Reading
    print("%.2f °C" % celsius(r.value))              # Convert for display, (k K) → float °C
