'use strict';
// Full-stage source interfaces: Vector3Source and ImageSource. See specs/source_interface.md.

const { ScalarSource, Channel } = require('../source');

/** Interface of a source whose read() resolves to one Reading with a 3-vector [x, y, z]. */
class Vector3Source extends ScalarSource {}

/** Interface of a source whose read() resolves to one Reading with a row-major array. */
class ImageSource extends ScalarSource {
    /** @returns {number} Number of columns. */
    width() {
        throw new Error('width() is not implemented');
    }

    /** @returns {number} Number of rows. */
    height() {
        throw new Error('height() is not implemented');
    }
}

class VectorChannel extends Vector3Source {
    constructor(sensor, index) {
        super();
        this._inner = new Channel(sensor, index);
    }

    quantities() { return this._inner.quantities(); }
    read() { return this._inner.read(); }
    trigger() { return this._inner.trigger(); }
    isReady() { return this._inner.isReady(); }
    minInterval() { return this._inner.minInterval(); }
    close() { return this._inner.close(); }
}

class ImageChannel extends ImageSource {
    constructor(sensor, index, width, height) {
        super();
        this._inner = new Channel(sensor, index);
        this._width = width;
        this._height = height;
    }

    quantities() { return this._inner.quantities(); }
    read() { return this._inner.read(); }
    trigger() { return this._inner.trigger(); }
    isReady() { return this._inner.isReady(); }
    minInterval() { return this._inner.minInterval(); }
    close() { return this._inner.close(); }
    width() { return this._width; }
    height() { return this._height; }
}

module.exports = { Vector3Source, ImageSource, VectorChannel, ImageChannel };
