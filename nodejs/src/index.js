'use strict';
/**
 * periph-sensors, Minimal stage: readings, sources, Ema, Median and Poller.
 * `require('periph-sensors/full')` adds the Full stage.
 */

const model = require('./model');
const { ErrorCode, fromError, isStale } = require('./errors');
const { Sensor, ScalarSource, MockSource } = require('./source');
const { Filter, Ema, Median } = require('./filters');
const { Poller } = require('./poller');

const { VECTORS, sleepMs, ...publicModel } = model;

module.exports = {
    ...publicModel,
    ErrorCode, fromError, isStale,
    Sensor, ScalarSource, MockSource,
    Filter, Ema, Median,
    Poller,
};
