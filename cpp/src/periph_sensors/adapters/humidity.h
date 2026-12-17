/** @file
 *  Sources for the periph humidity chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class HDC1008Minimal;
class HDC1080Minimal;
class HTU21DFMinimal;
class SHT31Minimal;
class Si7021Minimal;
class HS30xxMinimal;
class HS40xxMinimal;
class HTS221Minimal;
class HTU31DMinimal;
class SHTC3Minimal;
template <typename C>
class DHT11Minimal;

namespace periph_sensors {
namespace adapters {
namespace humidity {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Hdc1008Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static bool init(D& d) {
        d.init();
        return true;
    }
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
using Hdc1008Source = ps_detail::ChipSource<Hdc1008Chip<::HDC1008Minimal>>;

template <class D>
struct Hdc1080Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static bool init(D& d) {
        d.init();
        return true;
    }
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
using Hdc1080Source = ps_detail::ChipSource<Hdc1080Chip<::HDC1080Minimal>>;

template <class D>
struct Htu21dfChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static bool init(D& d) {
        d.init();
        return true;
    }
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
using Htu21dfSource = ps_detail::ChipSource<Htu21dfChip<::HTU21DFMinimal>>;

template <class D>
struct Sht31Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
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
using Sht31Source = ps_detail::ChipSource<Sht31Chip<::SHT31Minimal>>;

template <class D>
struct Si7021Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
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
using Si7021Source = ps_detail::ChipSource<Si7021Chip<::Si7021Minimal>>;

template <class D>
struct Hs30xxChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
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
using Hs30xxSource = ps_detail::ChipSource<Hs30xxChip<::HS30xxMinimal>>;

template <class D>
struct Hs40xxChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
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
using Hs40xxSource = ps_detail::ChipSource<Hs40xxChip<::HS40xxMinimal>>;

template <class D>
struct Hts221Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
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
using Hts221Source = ps_detail::ChipSource<Hts221Chip<::HTS221Minimal>>;

template <class D>
struct Htu31dChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static bool init(D& d) {
        d.init();
        return true;
    }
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
using Htu31dSource = ps_detail::ChipSource<Htu31dChip<::HTU31DMinimal>>;

template <class D>
struct Shtc3Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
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
using Shtc3Source = ps_detail::ChipSource<Shtc3Chip<::SHTC3Minimal>>;
template <class D, class C>
struct Dht11Chip : ps_detail::ChipBase<D, C> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr double interval = 2;
    static constexpr bool probed = false;
    static constexpr bool self_checked = true;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}, {Quantity::HUMIDITY_REL, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx&) {
        return d.read(v[0], v[1]) ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
/** DHT11 sits on a platform-specific DHTxx connection class C, e.g.
 *  Dht11Source<DHTxxConnectionLinux>. */
template <class C>
using Dht11Source = ps_detail::ChipSource<Dht11Chip<::DHT11Minimal<C>, C>>;

}  // namespace humidity
}  // namespace adapters
}  // namespace periph_sensors
