"""Sources for the periph humidity chips. See specs/adapters.md."""

from ._base import C, ChipSource, PCT, Q


def _read(t, h):
    return (("read", (), ((t, Q.TEMPERATURE, "", C), (h, Q.HUMIDITY_REL, "", PCT))),)


_TUPLE = _read(0, 1)
_DICT = _read("temperature_c", "humidity_pct")


class Dht11Source(ChipSource):
    """DHT11: temperature, relative humidity."""
    _path, _driver, _calls, _interval = "humidity.dht11", "DHT11Minimal", _TUPLE, 2.0


class Hdc1008Source(ChipSource):
    """HDC1008: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.hdc1008", "HDC1008Minimal", _TUPLE


class Hdc1080Source(ChipSource):
    """HDC1080: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.hdc1080", "HDC1080Minimal", _TUPLE


class Htu21dfSource(ChipSource):
    """HTU21DF: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.htu21df", "HTU21DFMinimal", _TUPLE


class Sht31Source(ChipSource):
    """SHT31: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.sht31", "SHT31Minimal", _TUPLE


class Si7021Source(ChipSource):
    """Si7021: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.si7021", "Si7021Minimal", _TUPLE


class Hs30xxSource(ChipSource):
    """HS30xx: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.hs30xx", "HS30xxMinimal", _DICT


class Hs40xxSource(ChipSource):
    """HS40xx: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.hs40xx", "HS40xxMinimal", _DICT


class Hts221Source(ChipSource):
    """HTS221: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.hts221", "HTS221Minimal", _DICT


class Htu31dSource(ChipSource):
    """HTU31D: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.htu31d", "HTU31DMinimal", _DICT


class Shtc3Source(ChipSource):
    """SHTC3: temperature, relative humidity."""
    _path, _driver, _calls = "humidity.shtc3", "SHTC3Minimal", _DICT
