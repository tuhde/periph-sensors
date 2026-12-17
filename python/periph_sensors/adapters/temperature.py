"""Sources for the periph temperature chips. See specs/adapters.md."""

from .._source_full import ImageSource
from ..model import Reading
from ..source import _Channel
from ._base import C, ChipSource, Q, call

_T = (call("read_temperature", Q.TEMPERATURE, C),)


class Lm75bSource(ChipSource):
    """LM75B: temperature."""
    _path, _driver, _calls = "temperature.lm75b", "LM75BMinimal", _T


class Mcp9808Source(ChipSource):
    """MCP9808: temperature."""
    _path, _driver, _calls = "temperature.mcp9808", "MCP9808Minimal", _T


class Stds75Source(ChipSource):
    """STDS75: temperature."""
    _path, _driver, _calls = "temperature.stds75", "STDS75Minimal", _T


class Tmp102Source(ChipSource):
    """TMP102: temperature."""
    _path, _driver, _calls = "temperature.tmp102", "TMP102Minimal", _T


class Tmp117Source(ChipSource):
    """TMP117: temperature. The driver returns -256 °C until the first conversion is done."""
    _path, _driver, _calls = "temperature.tmp117", "TMP117Minimal", _T


class Mlx90614Source(ChipSource):
    """MLX90614: temperature on channel "object"."""
    _path, _driver = "temperature.mlx90614", "MLX90614Minimal"
    _calls = (call("read_object_temperature", Q.TEMPERATURE, C, "object"),)


class Mlx90632Source(ChipSource):
    """MLX90632: temperature on channels "object" and "ambient"."""
    _path, _driver = "temperature.mlx90632", "MLX90632Minimal"
    _calls = (("read", (), ((0, Q.TEMPERATURE, "object", C), (1, Q.TEMPERATURE, "ambient", C))),)


class Tmp007Source(ChipSource):
    """TMP007: temperature on channels "object" and "die"."""
    _path, _driver = "temperature.tmp007", "TMP007Minimal"
    _calls = (call("object_temperature", Q.TEMPERATURE, C, "object"),
              call("die_temperature", Q.TEMPERATURE, C, "die"))


class _Image(ImageSource):
    def __init__(self, sensor):
        self._inner = _Channel(sensor, 0)
        self._sensor = sensor

    def quantities(self):
        return self._inner.quantities()

    def read(self):
        return self._inner.read()

    def trigger(self):
        self._inner.trigger()

    def is_ready(self):
        return self._inner.is_ready()

    def min_interval(self):
        return self._inner.min_interval()

    def close(self):
        self._inner.close()

    def width(self):
        return self._sensor.width()

    def height(self):
        return self._sensor.height()


class Mlx90640Source(ChipSource):
    """MLX90640: a 32x24 thermal image on channel "object" and a scalar "ambient".

    channel(Quantity.TEMPERATURE, "object") is an ImageSource whose value is a row-major
    list in K. Failed pixels are NaN and do not make the reading an error.
    """

    _path, _driver = "temperature.mlx90640", "MLX90640Minimal"
    # The frame is converted in _measure(); only the ambient value is a plain call.
    _calls = (call("read_ambient", Q.TEMPERATURE, C, "ambient"),)

    def quantities(self):
        return [(Q.TEMPERATURE, "object"), (Q.TEMPERATURE, "ambient")]

    def width(self):
        """Number of columns."""
        return 32

    def height(self):
        """Number of rows."""
        return 24

    def channel(self, quantity, channel=""):
        if (quantity, channel) == (Q.TEMPERATURE, "object"):
            return _Image(self)
        return ChipSource.channel(self, quantity, channel)

    def _measure(self, t_ms):
        # A new list: the driver keeps a reference to the one it returns.
        frame = [x + 273.15 for x in self.driver.read_frame()]
        return [Reading(frame, Q.TEMPERATURE, t_ms, "object")] + ChipSource._measure(self, t_ms)
