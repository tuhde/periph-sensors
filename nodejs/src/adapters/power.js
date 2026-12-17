'use strict';
/** Sources for the periph power chips. */

const { C, PCT, SI, WH, Q, call, chip, toReading, ChipSource } = require('./_base');

const V = call('voltage', Q.VOLTAGE, SI);
const I = call('current', Q.CURRENT, SI);
const P = call('power', Q.POWER, SI);
const shunt = [V, call('shuntVoltage', Q.VOLTAGE, SI, 'shunt'), I, P];
const power = (file, cls, calls, options) => chip(`power/${file}`, cls, calls, options);

/**
 * ADE7953: energy is the total since construction of the source. The driver's activeEnergy()
 * clears the chip's accumulator, so nothing else should call it.
 */
class Ade7953Base extends ChipSource {
    constructor(driver, options = {}) {
        super(driver, options);
        this._wh = 0;
    }

    quantities() {
        return [...super.quantities(), [Q.ENERGY, '']];
    }

    async _measure(tMs) {
        const readings = await super._measure(tMs);
        // Last, so that no later failure can lose what this call cleared from the chip.
        const wh = await this.driver.activeEnergy();
        let total = null;
        if (wh != null && !Number.isNaN(wh)) {
            this._wh += wh;
            total = this._wh;
        }
        readings.push(toReading(total, Q.ENERGY, '', WH, tMs));
        return readings;
    }
}

module.exports = {
    Ina219Source: power('ina219', 'INA219Minimal', shunt, { initMethods: ['_writeReg'] }),
    Ina226Source: power('ina226', 'INA226Minimal', shunt, { initMethods: ['_writeReg'] }),
    Ina260Source: power('ina260', 'INA260Minimal', [V, I, P]),
    Ltc4151Source: power('ltc4151', 'LTC4151Minimal', [V, I, P]),
    Ina3221Source: power('ina3221', 'INA3221Minimal', [1, 2, 3].flatMap((n) => [
        call('voltage', Q.VOLTAGE, SI, `ch${n}`, [n]),
        call('current', Q.CURRENT, SI, `ch${n}`, [n]),
        call('power', Q.POWER, SI, `ch${n}`, [n]),
    ])),
    Ade7953Source: power('ade7953', 'ADE7953Minimal', [V, I, call('activePower', Q.POWER, SI)],
        { initMethods: ['_initChip'], base: Ade7953Base }),
    Lm25066Source: power('lm25066', 'LM25066Minimal', [
        call('voltageIn', Q.VOLTAGE, SI), call('voltageOut', Q.VOLTAGE, SI, 'out'), I, P,
        call('temperature', Q.TEMPERATURE, C, 'internal'),
    ]),
    Axp2101Source: power('axp2101', 'AXP2101Minimal', [
        call('batteryVoltage', Q.VOLTAGE, SI), call('batteryPercent', Q.CHARGE_STATE, PCT),
    ]),
    Lc709203fSource: power('lc709203f', 'LC709203FMinimal', [
        V, call('percent', Q.CHARGE_STATE, PCT), call('temperature', Q.TEMPERATURE, C, 'cell'),
    ]),
    Max17048Source: power('max17048', 'MAX17048Minimal', [V, call('percent', Q.CHARGE_STATE, PCT)]),
};
