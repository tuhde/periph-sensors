/** @file
 *  Sources for the periph magnetometer chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class AK8975Minimal;
class IST8310Minimal;
class MAG3110Minimal;
class HMC5883LMinimal;

namespace periph_sensors {
namespace adapters {
namespace magnetometer {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Ak8975Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (d.read_field(v[0], v[1], v[2])) return ErrorCode::NONE;
        if (d.last_error() == D::ERR_OVERFLOW) return ErrorCode::RANGE;
        return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
    }
};
using Ak8975Source = ps_detail::ChipSource<Ak8975Chip<::AK8975Minimal>>;

template <class D>
struct Ist8310Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (d.read_field(v[0], v[1], v[2])) return ErrorCode::NONE;
        return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
    }
};
using Ist8310Source = ps_detail::ChipSource<Ist8310Chip<::IST8310Minimal>>;

template <class D>
struct Mag3110Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (d.read_field(v[0], v[1], v[2])) return ErrorCode::NONE;
        return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
    }
};
using Mag3110Source = ps_detail::ChipSource<Mag3110Chip<::MAG3110Minimal>>;

template <class D>
struct Hmc5883lChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        return d.magnetic_field(v[0], v[1], v[2]) ? ErrorCode::NONE : ErrorCode::RANGE;
    }
};
using Hmc5883lSource = ps_detail::ChipSource<Hmc5883lChip<::HMC5883LMinimal>>;

}  // namespace magnetometer
}  // namespace adapters
}  // namespace periph_sensors
