/** @file
 *  Sources for the periph gas chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class CCS811Minimal;
class ENS160Minimal;
class SGP30Minimal;
class RRH46410Minimal;
class RRH62000Minimal;
class SCD30Minimal;
class SCD40Minimal;
class SCD41Minimal;
class SPS30Minimal;

namespace periph_sensors {
namespace adapters {
namespace gas {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Ccs811Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "equivalent", PERIPH_SENSORS_PPM},
                                              {Quantity::TVOC, "", PERIPH_SENSORS_PPB}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        uint16_t eco2 = 0, tvoc = 0;
        if (!d.read(eco2, tvoc)) return ErrorCode::BUS;
        v[0] = eco2;
        v[1] = tvoc;
        return ErrorCode::NONE;
    }
};
using Ccs811Source = ps_detail::ChipSource<Ccs811Chip<::CCS811Minimal>>;

template <class D>
struct Ens160Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "equivalent", PERIPH_SENSORS_PPM},
                                              {Quantity::TVOC, "", PERIPH_SENSORS_PPB}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (d.status() == 3) return ErrorCode::NOT_READY;
        uint8_t aqi = 0;
        if (!d.read_air_quality(aqi, v[1], v[0])) return d.status() != 0 ? ErrorCode::NOT_READY : ErrorCode::BUS;
        uint8_t status = d.status();
        if (status == 3) return ErrorCode::NOT_READY;
        ctx.suspect = status != 0;
        return ErrorCode::NONE;
    }
};
using Ens160Source = ps_detail::ChipSource<Ens160Chip<::ENS160Minimal>>;

template <class D>
struct Sgp30Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    struct State {
        uint32_t start_ms = 0;
        bool warm = false;
    };
    static void start(State& s, uint32_t now) {
        s.start_ms = now;
        s.warm = false;
    }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "equivalent", PERIPH_SENSORS_PPM},
                                              {Quantity::TVOC, "", PERIPH_SENSORS_PPB}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ErrorCode::BUS;
        v[0] = (float)m.co2eq_ppm;
        v[1] = (float)m.tvoc_ppb;
        // Latched: the age is not evaluated again, so a wrapping clock cannot undo it.
        if (!ctx.state.warm) ctx.state.warm = ticks_diff(ctx.t_ms, ctx.state.start_ms) >= 15000;
        ctx.suspect = !ctx.state.warm;
        return ErrorCode::NONE;
    }
};
using Sgp30Source = ps_detail::ChipSource<Sgp30Chip<::SGP30Minimal>>;

template <class D>
struct Rrh46410Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 3;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "equivalent", PERIPH_SENSORS_PPM},
                                              {Quantity::TVOC_MASS, "", PERIPH_SENSORS_MGM3}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
        v[0] = (float)m.eco2_ppm;
        v[1] = (float)m.tvoc_mg_m3;
        ctx.suspect = !m.warmed_up;
        return ErrorCode::NONE;
    }
};
using Rrh46410Source = ps_detail::ChipSource<Rrh46410Chip<::RRH46410Minimal>>;

template <class D>
struct Rrh62000Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 7;
    static constexpr size_t VALUES = 7;
    static constexpr double interval = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PM_MASS, "pm1", PERIPH_SENSORS_UGM3},
                                              {Quantity::PM_MASS, "pm2_5", PERIPH_SENSORS_UGM3},
                                              {Quantity::PM_MASS, "pm10", PERIPH_SENSORS_UGM3},
                                              {Quantity::TVOC_MASS, "", PERIPH_SENSORS_UGM3},
                                              {Quantity::CO2, "equivalent", PERIPH_SENSORS_PPM},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
        v[0] = (float)m.pm1_ug_m3;
        v[1] = (float)m.pm2_5_ug_m3;
        v[2] = (float)m.pm10_ug_m3;
        v[3] = (float)m.tvoc;
        v[4] = (float)m.eco2_ppm;
        v[5] = (float)m.temperature_c;
        v[6] = (float)m.humidity_rh;
        return ErrorCode::NONE;
    }
};
using Rrh62000Source = ps_detail::ChipSource<Rrh62000Chip<::RRH62000Minimal>>;

template <class D>
struct Scd30Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static constexpr double interval = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "", PERIPH_SENSORS_PPM},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
        v[0] = (float)m.co2_ppm;
        v[1] = (float)m.temperature_c;
        v[2] = (float)m.humidity_rh;
        return ErrorCode::NONE;
    }
};
using Scd30Source = ps_detail::ChipSource<Scd30Chip<::SCD30Minimal>>;

template <class D>
struct Scd40Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static constexpr double interval = 5;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "", PERIPH_SENSORS_PPM},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
        v[0] = (float)m.co2_ppm;
        v[1] = (float)m.temperature_c;
        v[2] = (float)m.humidity_rh;
        return ErrorCode::NONE;
    }
};
using Scd40Source = ps_detail::ChipSource<Scd40Chip<::SCD40Minimal>>;

template <class D>
struct Scd41Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static constexpr double interval = 5;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::CO2, "", PERIPH_SENSORS_PPM},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
        v[0] = (float)m.co2_ppm;
        v[1] = (float)m.temperature_c;
        v[2] = (float)m.humidity_rh;
        return ErrorCode::NONE;
    }
};
using Scd41Source = ps_detail::ChipSource<Scd41Chip<::SCD41Minimal>>;

template <class D>
struct Sps30Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 4;
    static constexpr size_t VALUES = 4;
    static constexpr double interval = 1;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PM_MASS, "pm1", PERIPH_SENSORS_UGM3},
                                              {Quantity::PM_MASS, "pm2_5", PERIPH_SENSORS_UGM3},
                                              {Quantity::PM_MASS, "pm4", PERIPH_SENSORS_UGM3},
                                              {Quantity::PM_MASS, "pm10", PERIPH_SENSORS_UGM3}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        typename ps_detail::ArgOf<decltype(&D::read)>::type m{};
        if (!d.read(m)) return ps_detail::from_last_error(d.last_error(), D::ERR_TIMEOUT);
        v[0] = (float)m.pm1_0;
        v[1] = (float)m.pm2_5;
        v[2] = (float)m.pm4_0;
        v[3] = (float)m.pm10;
        return ErrorCode::NONE;
    }
};
using Sps30Source = ps_detail::ChipSource<Sps30Chip<::SPS30Minimal>>;

}  // namespace gas
}  // namespace adapters
}  // namespace periph_sensors
