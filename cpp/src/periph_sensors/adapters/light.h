/** @file
 *  Sources for the periph light chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class APDS9930Minimal;
class MAX44009Minimal;
class BH1750Minimal;
class Tsl2591Minimal;
class TSL2561Minimal;
class Veml7700Minimal;
class Vcnl4040Minimal;
class Vcnl4200Minimal;
class VEML6070Full;
class Veml6075Full;

namespace periph_sensors {
namespace adapters {
namespace light {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Apds9930Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.lux();
        return ErrorCode::NONE;
    }
};
using Apds9930Source = ps_detail::ChipSource<Apds9930Chip<::APDS9930Minimal>>;

template <class D>
struct Max44009Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.lux();
        return ErrorCode::NONE;
    }
};
using Max44009Source = ps_detail::ChipSource<Max44009Chip<::MAX44009Minimal>>;

template <class D>
struct Bh1750Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static bool init(D& d) {
        d.init();
        return true;
    }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[0])) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Bh1750Source = ps_detail::ChipSource<Bh1750Chip<::BH1750Minimal>>;

template <class D>
struct Tsl2591Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.read();
        if (d.lastError() == D::ERR_SATURATED) return ErrorCode::RANGE;
        if (d.lastError() == D::ERR_TIMEOUT) return ErrorCode::TIMEOUT;
        return d.lastError() == D::ERR_NONE ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
using Tsl2591Source = ps_detail::ChipSource<Tsl2591Chip<::Tsl2591Minimal>>;

template <class D>
struct Tsl2561Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readLux();
        if (d.lastError() == D::ERR_SATURATED) return ErrorCode::RANGE;
        return d.lastError() == D::ERR_NONE ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
using Tsl2561Source = ps_detail::ChipSource<Tsl2561Chip<::TSL2561Minimal>>;

template <class D>
struct Veml7700Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readLux();
        return d.lastError() == D::ERR_NONE ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
using Veml7700Source = ps_detail::ChipSource<Veml7700Chip<::Veml7700Minimal>>;

template <class D>
struct Vcnl4040Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readLux();
        return d.lastError() == D::ERR_NONE ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
using Vcnl4040Source = ps_detail::ChipSource<Vcnl4040Chip<::Vcnl4040Minimal>>;

template <class D>
struct Vcnl4200Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ILLUMINANCE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readLux();
        return d.lastError() == D::ERR_NONE ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
using Vcnl4200Source = ps_detail::ChipSource<Vcnl4200Chip<::Vcnl4200Minimal>>;

template <class D>
struct Veml6070Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    /** Set with source.state().rset_kohm: the RSET resistor in kOhm. */
    struct State {
        float rset_kohm = 300;
    };
    static void start(State&, uint32_t) {}
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::IRRADIANCE, "uva", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.readIrradiance(v[0], ctx.state.rset_kohm)) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Veml6070Source = ps_detail::ChipSource<Veml6070Chip<::VEML6070Full>>;

template <class D>
struct Veml6075Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::IRRADIANCE, "uva", PERIPH_SENSORS_SI},
                                              {Quantity::IRRADIANCE, "uvb", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readUvaIrradiance();
        if (v[0] != v[0]) return ErrorCode::BUS;
        v[1] = d.readUvbIrradiance();
        return v[1] != v[1] ? ErrorCode::BUS : ErrorCode::NONE;
    }
};
using Veml6075Source = ps_detail::ChipSource<Veml6075Chip<::Veml6075Full>>;

}  // namespace light
}  // namespace adapters
}  // namespace periph_sensors
