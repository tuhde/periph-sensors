"""Sources for the periph power chips. See specs/adapters.md."""

from ._base import C, ChipSource, PCT, Q, SI, WH, call, to_reading

_V = call("voltage", Q.VOLTAGE, SI)
_I = call("current", Q.CURRENT, SI)
_P = call("power", Q.POWER, SI)
_VIP = (_V, _I, _P)
_SHUNT = (_V, call("shunt_voltage", Q.VOLTAGE, SI, "shunt"), _I, _P)


class Ina219Source(ChipSource):
    """INA219: bus voltage, shunt voltage, current, power."""
    _path, _driver, _calls = "power.ina219", "INA219Minimal", _SHUNT


class Ina226Source(ChipSource):
    """INA226: bus voltage, shunt voltage, current, power."""
    _path, _driver, _calls = "power.ina226", "INA226Minimal", _SHUNT


class Ina260Source(ChipSource):
    """INA260: voltage, current, power."""
    _path, _driver, _calls = "power.ina260", "INA260Minimal", _VIP


class Ltc4151Source(ChipSource):
    """LTC4151: voltage, current, power."""
    _path, _driver, _calls = "power.ltc4151", "LTC4151Minimal", _VIP


class Ina3221Source(ChipSource):
    """INA3221: voltage, current and power on channels "ch1", "ch2", "ch3"."""
    _path, _driver = "power.ina3221", "INA3221Minimal"
    _calls = tuple(call(m, q, SI, "ch%d" % n, args=(n,)) for n in (1, 2, 3)
                   for m, q in (("voltage", Q.VOLTAGE), ("current", Q.CURRENT),
                                ("power", Q.POWER)))


class Ade7953Source(ChipSource):
    """ADE7953: RMS voltage, RMS current, active power, active energy.

    Energy is the total since construction of the source. The driver's active_energy()
    clears the chip's accumulator, so nothing else should call it.
    """

    _path, _driver = "power.ade7953", "ADE7953Minimal"
    _calls = (_V, _I, call("active_power", Q.POWER, SI))

    def __init__(self, *args, **kwargs):
        ChipSource.__init__(self, *args, **kwargs)
        self._wh = 0.0

    def quantities(self):
        return ChipSource.quantities(self) + [(Q.ENERGY, "")]

    def _measure(self, t_ms):
        readings = ChipSource._measure(self, t_ms)
        # Last, so that no later failure can lose what this call cleared from the chip.
        wh = self.driver.active_energy()
        total = None
        if wh is not None and wh == wh:
            self._wh += wh
            total = self._wh
        readings.append(to_reading(total, Q.ENERGY, "", WH, t_ms))
        return readings


class Lm25066Source(ChipSource):
    """LM25066: input and output ("out") voltage, current, power, temperature ("internal")."""
    _path, _driver = "power.lm25066", "LM25066Minimal"
    _calls = (call("voltage_in", Q.VOLTAGE, SI), call("voltage_out", Q.VOLTAGE, SI, "out"),
              _I, _P, call("temperature", Q.TEMPERATURE, C, "internal"))


class Axp2101Source(ChipSource):
    """AXP2101: battery voltage, state of charge."""
    _path, _driver = "power.axp2101", "AXP2101Minimal"
    _calls = (call("battery_voltage", Q.VOLTAGE, SI), call("battery_percent", Q.CHARGE_STATE, PCT))


class Lc709203fSource(ChipSource):
    """LC709203F: cell voltage, state of charge, temperature ("cell")."""
    _path, _driver = "power.lc709203f", "LC709203FMinimal"
    _calls = (_V, call("percent", Q.CHARGE_STATE, PCT), call("temperature", Q.TEMPERATURE, C, "cell"))


class Max17048Source(ChipSource):
    """MAX17048: cell voltage, state of charge."""
    _path, _driver = "power.max17048", "MAX17048Minimal"
    _calls = (_V, call("percent", Q.CHARGE_STATE, PCT))
