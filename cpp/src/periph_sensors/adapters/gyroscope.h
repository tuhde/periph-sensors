/** @file
 *  Sources for the periph gyroscope chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class FXAS21002CMinimal;
class L3gd20hMinimal;
class L3G4200DMinimal;
class ITG3200Minimal;

namespace periph_sensors {
namespace adapters {
namespace gyroscope {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Fxas21002cChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.gyro(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Fxas21002cSource = ps_detail::ChipSource<Fxas21002cChip<::FXAS21002CMinimal>>;

template <class D>
struct L3gd20hChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.gyro(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using L3gd20hSource = ps_detail::ChipSource<L3gd20hChip<::L3gd20hMinimal>>;

template <class D>
struct L3g4200dChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.angular_rate(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using L3g4200dSource = ps_detail::ChipSource<L3g4200dChip<::L3G4200DMinimal>>;

template <class D>
struct Itg3200Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static bool init(D& d) {
        d.init();
        return true;
    }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_DPS}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.readGyro(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Itg3200Source = ps_detail::ChipSource<Itg3200Chip<::ITG3200Minimal>>;

}  // namespace gyroscope
}  // namespace adapters
}  // namespace periph_sensors
