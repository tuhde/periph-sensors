"""Sources for the periph pressure chips: pressure, temperature. See specs/adapters.md."""

from ._base import C, ChipSource, HPA, Q, SI, call


def _methods(prefix, conv):
    return (call(prefix + "pressure", Q.PRESSURE, conv),
            call(prefix + "temperature", Q.TEMPERATURE, C))


_PA = _methods("", SI)
_HPA = _methods("", HPA)
_READ_PA = _methods("read_", SI)
_DICT = (("read", (), (("pressure_pa", Q.PRESSURE, "", SI),
                       ("temperature_c", Q.TEMPERATURE, "", C))),)


class Bmp085Source(ChipSource):
    """BMP085: pressure, temperature."""
    _path, _driver, _calls = "pressure.bmp085", "BMP085Minimal", _PA


class Bmp180Source(ChipSource):
    """BMP180: pressure, temperature."""
    _path, _driver, _calls = "pressure.bmp180", "BMP180Minimal", _PA


class Bmp581Source(ChipSource):
    """BMP581: pressure, temperature."""
    _path, _driver, _calls = "pressure.bmp581", "BMP581Minimal", _PA


class Lps22dfSource(ChipSource):
    """LPS22DF: pressure, temperature."""
    _path, _driver, _calls = "pressure.lps22df", "LPS22DFMinimal", _PA


class Lps22hbSource(ChipSource):
    """LPS22HB: pressure, temperature."""
    _path, _driver, _calls = "pressure.lps22hb", "LPS22HBMinimal", _PA


class Lps33hwSource(ChipSource):
    """LPS33HW: pressure, temperature."""
    _path, _driver, _calls = "pressure.lps33hw", "LPS33HWMinimal", _PA


class Bmp280Source(ChipSource):
    """BMP280: pressure, temperature."""
    _path, _driver, _calls = "pressure.bmp280", "BMP280Minimal", _HPA


class Bmp384Source(ChipSource):
    """BMP384: pressure, temperature."""
    _path, _driver, _calls = "pressure.bmp384", "BMP384Minimal", _HPA


class Lps28dfwSource(ChipSource):
    """LPS28DFW: pressure, temperature."""
    _path, _driver, _calls = "pressure.lps28dfw", "LPS28DFWMinimal", _methods("read_", HPA)


class Mpl115a2Source(ChipSource):
    """MPL115A2: pressure, temperature (the driver's temperature is approximate)."""
    _path, _driver, _calls = "pressure.mpl115a2", "MPL115A2Minimal", _READ_PA


class Mpl3115a2Source(ChipSource):
    """MPL3115A2: pressure, temperature."""
    _path, _driver, _calls = "pressure.mpl3115a2", "MPL3115A2Minimal", _READ_PA


class Ms5607Source(ChipSource):
    """MS5607: pressure, temperature."""
    _path, _driver, _calls = "pressure.ms5607", "MS5607Minimal", _DICT


class Ms5611Source(ChipSource):
    """MS5611: pressure, temperature."""
    _path, _driver, _calls = "pressure.ms5611", "MS5611Minimal", _DICT


class Spl06Source(ChipSource):
    """SPL06: pressure, temperature."""
    _path, _driver, _calls = "pressure.spl06", "SPL06Minimal", _DICT
