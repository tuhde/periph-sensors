/** @file
 *  Sources for the periph environmental chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class AHT10Minimal;
class AHT20Minimal;
class AHT21Minimal;
class AM2315Minimal;
class AM2320Minimal;
class BME280Minimal;
class BME680Minimal;
class BME688Minimal;

namespace periph_sensors {
namespace adapters {
namespace environmental {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Aht10Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 1;
    // read() succeeds on a zero-filled status byte, so bus failures are caught by the probe.
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[0], v[1])) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Aht10Source = ps_detail::ChipSource<Aht10Chip<::AHT10Minimal>>;

template <class D>
struct Aht20Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 1;
    // read() succeeds on a zero-filled status byte, so bus failures are caught by the probe.
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[0], v[1])) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Aht20Source = ps_detail::ChipSource<Aht20Chip<::AHT20Minimal>>;

template <class D>
struct Aht21Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1]);
        return ErrorCode::NONE;
    }
};
using Aht21Source = ps_detail::ChipSource<Aht21Chip<::AHT21Minimal>>;

template <class D>
struct Am2315Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 2;
    static constexpr bool self_checked = true;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[0], v[1])) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Am2315Source = ps_detail::ChipSource<Am2315Chip<::AM2315Minimal>>;

template <class D>
struct Am2320Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 2;
    static constexpr bool self_checked = true;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[0], v[1])) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Am2320Source = ps_detail::ChipSource<Am2320Chip<::AM2320Minimal>>;

template <class D>
struct Bme280Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT},
                                              {Quantity::PRESSURE, "", PERIPH_SENSORS_HPA}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.temperature();
        v[1] = d.humidity();
        v[2] = d.pressure();
        return ErrorCode::NONE;
    }
};
using Bme280Source = ps_detail::ChipSource<Bme280Chip<::BME280Minimal>>;

template <class D>
struct Bme680Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT},
                                              {Quantity::PRESSURE, "", PERIPH_SENSORS_HPA}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.temperature();
        v[1] = d.humidity();
        v[2] = d.pressure();
        return ErrorCode::NONE;
    }
};
using Bme680Source = ps_detail::ChipSource<Bme680Chip<::BME680Minimal>>;

template <class D>
struct Bme688Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C},
                                              {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT},
                                              {Quantity::PRESSURE, "", PERIPH_SENSORS_HPA}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.temperature();
        v[1] = d.humidity();
        v[2] = d.pressure();
        return ErrorCode::NONE;
    }
};
using Bme688Source = ps_detail::ChipSource<Bme688Chip<::BME688Minimal>>;

}  // namespace environmental
}  // namespace adapters
}  // namespace periph_sensors
