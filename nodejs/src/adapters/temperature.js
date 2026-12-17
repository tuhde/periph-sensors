'use strict';
/** Sources for the periph temperature chips. */

const { ImageChannel } = require('../full/source');
const { Reading } = require('../model');
const { C, Q, call, chip, ChipSource } = require('./_base');

const t = [call('readTemperature', Q.TEMPERATURE, C)];
const temp = (file, cls, calls, options) => chip(`temperature/${file}`, cls, calls, options);

/**
 * MLX90640: a 32x24 thermal image on channel "object" and a scalar "ambient".
 * channel(Quantity.TEMPERATURE, 'object') is an ImageSource whose value is a row-major array
 * in K. Failed pixels are NaN and do not make the reading an error.
 */
class Mlx90640Base extends ChipSource {
    quantities() {
        return [[Q.TEMPERATURE, 'object'], [Q.TEMPERATURE, 'ambient']];
    }

    /** @returns {number} Number of columns. */
    width() {
        return 32;
    }

    /** @returns {number} Number of rows. */
    height() {
        return 24;
    }

    _makeChannel(index) {
        if (index === 0) return new ImageChannel(this, 0, this.width(), this.height());
        return super._makeChannel(index);
    }

    async _measure(tMs) {
        // A new array: the driver keeps a reference to the one it returns.
        const frame = Array.from(await this.driver.readFrame(), (x) => x + 273.15);
        return [new Reading(frame, Q.TEMPERATURE, tMs, { channel: 'object' }),
            ...await super._measure(tMs)];
    }
}

module.exports = {
    Lm75bSource: temp('lm75b', 'LM75BMinimal', t),
    Mcp9808Source: temp('mcp9808', 'MCP9808Minimal', t),
    Stds75Source: temp('stds75', 'STDS75Minimal', t),
    Tmp102Source: temp('tmp102', 'TMP102Minimal', t),
    Tmp117Source: temp('tmp117', 'TMP117Minimal', t),
    Mlx90614Source: temp('mlx90614', 'MLX90614Minimal',
        [call('readObjectTemperature', Q.TEMPERATURE, C, 'object')]),
    Mlx90632Source: temp('mlx90632', 'MLX90632Minimal', [{ method: 'read', args: [], outputs: [
        ['objectC', Q.TEMPERATURE, 'object', C], ['ambientC', Q.TEMPERATURE, 'ambient', C],
    ] }]),
    Tmp007Source: temp('tmp007', 'TMP007Minimal', [
        call('objectTemperature', Q.TEMPERATURE, C, 'object'),
        call('dieTemperature', Q.TEMPERATURE, C, 'die'),
    ]),
    // The frame is converted in _measure(); only the ambient value is a plain call.
    Mlx90640Source: temp('mlx90640', 'MLX90640Minimal',
        [call('readAmbient', Q.TEMPERATURE, C, 'ambient')], { base: Mlx90640Base }),
};
