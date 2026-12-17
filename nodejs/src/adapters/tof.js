'use strict';
/** Sources for the periph time-of-flight chips: distance. */

const { MM, Q, call, chip, errorReading, ErrorCode, ChipSource } = require('./_base');

/** A measurement the driver flags as invalid gives ERROR / RANGE. */
class Checked extends ChipSource {
    async _measure(tMs) {
        const readings = await super._measure(tMs);
        if (!await this.driver.rangeValid()) return [errorReading(Q.DISTANCE, '', tMs, ErrorCode.RANGE)];
        return readings;
    }
}

const distance = [call('distance', Q.DISTANCE, MM)];

module.exports = {
    Vl53l0xSource: chip('tof/vl53l0x', 'VL53L0XMinimal', distance, { base: Checked }),
    Vl53l1xSource: chip('tof/vl53l1x', 'VL53L1XMinimal', distance, { base: Checked }),
    Vl6180xSource: chip('tof/vl6180x', 'VL6180XMinimal', [call('readRange', Q.DISTANCE, MM)]),
};
