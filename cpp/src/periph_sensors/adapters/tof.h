/** @file
 *  Sources for the periph tof chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class VL53L0XMinimal;
class VL53L1XMinimal;
class VL6180XMinimal;

namespace periph_sensors {
namespace adapters {
namespace tof {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Vl53l0xChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::DISTANCE, "", PERIPH_SENSORS_MM}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        uint16_t mm = d.distance();
        if (ctx.bus_failed()) return ErrorCode::BUS;
        if (mm == D::TIMEOUT) return ErrorCode::TIMEOUT;
        if (!d.rangeValid()) return ErrorCode::RANGE;
        v[0] = mm;
        return ErrorCode::NONE;
    }
};
using Vl53l0xSource = ps_detail::ChipSource<Vl53l0xChip<::VL53L0XMinimal>>;

template <class D>
struct Vl53l1xChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::DISTANCE, "", PERIPH_SENSORS_MM}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        uint16_t mm = d.distance();
        if (ctx.bus_failed()) return ErrorCode::BUS;
        if (mm == D::TIMEOUT) return ErrorCode::TIMEOUT;
        if (!d.rangeValid()) return ErrorCode::RANGE;
        v[0] = mm;
        return ErrorCode::NONE;
    }
};
using Vl53l1xSource = ps_detail::ChipSource<Vl53l1xChip<::VL53L1XMinimal>>;

template <class D>
struct Vl6180xChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::DISTANCE, "", PERIPH_SENSORS_MM}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        uint8_t mm = 0;
        if (d.read_range(mm)) {
            v[0] = mm;
            return ErrorCode::NONE;
        }
        if (ctx.bus_failed()) return ErrorCode::BUS;
        return d.last_error() == D::ERROR_TIMEOUT ? ErrorCode::TIMEOUT : ErrorCode::RANGE;
    }
};
using Vl6180xSource = ps_detail::ChipSource<Vl6180xChip<::VL6180XMinimal>>;

}  // namespace tof
}  // namespace adapters
}  // namespace periph_sensors
