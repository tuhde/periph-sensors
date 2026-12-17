"""Sources for the periph environmental chips. See specs/adapters.md."""

from ._base import C, ChipSource, HPA, PCT, Q, call


def _keys():
    return (("read", (), (("temperature_c", Q.TEMPERATURE, "", C),
                          ("humidity_pct", Q.HUMIDITY_REL, "", PCT))),)


class Aht10Source(ChipSource):
    """AHT10: temperature, relative humidity."""
    _path, _driver, _calls, _interval = "environmental.aht10", "AHT10Minimal", _keys(), 1.0


class Aht20Source(ChipSource):
    """AHT20: temperature, relative humidity."""
    _path, _driver, _calls, _interval = "environmental.aht20", "AHT20Minimal", _keys(), 1.0


class Aht21Source(ChipSource):
    """AHT21: temperature, relative humidity."""
    _path, _driver, _calls, _interval = "environmental.aht21", "AHT21Minimal", _keys(), 1.0


class Am2315Source(ChipSource):
    """AM2315: temperature, relative humidity."""
    _path, _driver, _calls, _interval = "environmental.am2315", "AM2315Minimal", _keys(), 2.0


class Am2320Source(ChipSource):
    """AM2320: temperature, relative humidity."""
    _path, _driver, _calls, _interval = "environmental.am2320", "AM2320Minimal", _keys(), 2.0


_BME = (call("temperature", Q.TEMPERATURE, C), call("humidity", Q.HUMIDITY_REL, PCT),
        call("pressure", Q.PRESSURE, HPA))


class Bme280Source(ChipSource):
    """BME280: temperature, relative humidity, pressure."""
    _path, _driver, _calls = "environmental.bme280", "BME280Minimal", _BME


class Bme680Source(ChipSource):
    """BME680: temperature, relative humidity, pressure. Gas resistance is not exposed."""
    _path, _driver, _calls = "environmental.bme680", "BME680Minimal", _BME


class Bme688Source(ChipSource):
    """BME688: temperature, relative humidity, pressure. Gas resistance is not exposed."""
    _path, _driver, _calls = "environmental.bme688", "BME688Minimal", _BME
