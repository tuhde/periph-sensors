'use strict';
// Error codes, exception mapping and stale detection. See specs/errors.md.

const { ticksDiff } = require('./model');

/** Uniform error codes of ERROR readings. */
const ErrorCode = Object.freeze({
    NOT_READY: 'NOT_READY',
    TIMEOUT: 'TIMEOUT',
    BUS: 'BUS',
    RANGE: 'RANGE',
    NOT_SUPPORTED: 'NOT_SUPPORTED',
});

/**
 * Map an error thrown by a driver's read method to an ErrorCode. periph drivers report
 * timeouts as plain Errors, so the message is examined as well as `code` and `name`.
 * @param {*} err
 * @returns {string}
 */
function fromError(err) {
    const code = err && err.code;
    const name = err && err.name;
    if (code === 'ETIMEDOUT' || name === 'TimeoutError'
        || /time(d )?\s?out/i.test(String((err && err.message) || ''))) {
        return ErrorCode.TIMEOUT;
    }
    if (code === 'ENOTSUP' || code === 'EOPNOTSUPP' || name === 'NotSupportedError') {
        return ErrorCode.NOT_SUPPORTED;
    }
    return ErrorCode.BUS;
}

/** @returns {boolean} True if the age of `reading` at `nowMs` exceeds `staleAfterS` seconds. */
function isStale(reading, nowMs, staleAfterS) {
    return ticksDiff(nowMs, reading.tMs) > staleAfterS * 1000;
}

module.exports = { ErrorCode, fromError, isStale };
