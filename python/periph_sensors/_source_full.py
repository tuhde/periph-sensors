"""Full-stage source interfaces: Vector3Source and ImageSource. See specs/source_interface.md."""

from .source import ScalarSource, _Channel


class Vector3Source:
    """Interface of a source whose read() returns one Reading with a 3-tuple value (x, y, z)."""

    def quantities(self):
        """A one-element list with this source's (quantity, channel)."""
        raise NotImplementedError

    def read(self):
        """Return one Reading."""
        raise NotImplementedError

    def trigger(self):
        """Start a measurement. No-op by default."""

    def is_ready(self):
        """True if read() would not wait."""
        return True

    def min_interval(self):
        """Shortest time between two measurements in seconds; 0 if unrestricted."""
        return 0.0

    def close(self):
        """Release the source. Does not close the connection."""


class ImageSource(Vector3Source):
    """Interface of a source whose read() returns one Reading with a row-major array value."""

    def width(self):
        """Number of columns."""
        raise NotImplementedError

    def height(self):
        """Number of rows."""
        raise NotImplementedError


class _VectorChannel(Vector3Source):
    def __init__(self, sensor, index):
        self._inner = _Channel(sensor, index)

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
