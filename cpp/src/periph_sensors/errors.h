/** @file
 *  Stale detection. The error codes themselves are in model.h. See specs/errors.md.
 */
#pragma once
#include "model.h"

namespace periph_sensors {

/** True if the age of reading at now_ms exceeds stale_after_s seconds. */
inline bool is_stale(const Reading& reading, uint32_t now_ms, double stale_after_s) {
    return ticks_diff(now_ms, reading.t_ms) > stale_after_s * 1000;
}

/** Name of an error code, for logs. */
inline const char* name(ErrorCode code) {
    switch (code) {
        case ErrorCode::NONE: return "NONE";
        case ErrorCode::NOT_READY: return "NOT_READY";
        case ErrorCode::TIMEOUT: return "TIMEOUT";
        case ErrorCode::BUS: return "BUS";
        case ErrorCode::RANGE: return "RANGE";
        case ErrorCode::NOT_SUPPORTED: return "NOT_SUPPORTED";
    }
    return "?";
}

}  // namespace periph_sensors
