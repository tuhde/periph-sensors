/** @file
 *  Sources for the periph pressure chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class BMP085Minimal;
class BMP180Minimal;
class BMP581Minimal;
class LPS22DFMinimal;
class LPS22HBMinimal;
class LPS33HWMinimal;
class BMP280Minimal;
class BMP384Minimal;
class LPS28DFWMinimal;
class MPL115A2Minimal;
class MPL3115A2Minimal;
class MS5607Minimal;
class MS5611Minimal;
class SPL06Minimal;

namespace periph_sensors {
namespace adapters {
namespace pressure {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Bmp085Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Bmp085Source = ps_detail::ChipSource<Bmp085Chip<::BMP085Minimal>>;

template <class D>
struct Bmp180Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Bmp180Source = ps_detail::ChipSource<Bmp180Chip<::BMP180Minimal>>;

template <class D>
struct Bmp581Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Bmp581Source = ps_detail::ChipSource<Bmp581Chip<::BMP581Minimal>>;

template <class D>
struct Lps22dfChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    // The driver polls STATUS for data-ready without a timeout; this ends the poll when
    // the chip stops answering.
    static constexpr uint8_t failure_fill = 0xFF;
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Lps22dfSource = ps_detail::ChipSource<Lps22dfChip<::LPS22DFMinimal>>;

template <class D>
struct Lps22hbChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Lps22hbSource = ps_detail::ChipSource<Lps22hbChip<::LPS22HBMinimal>>;

template <class D>
struct Lps33hwChip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Lps33hwSource = ps_detail::ChipSource<Lps33hwChip<::LPS33HWMinimal>>;

template <class D>
struct Bmp280Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_HPA},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Bmp280Source = ps_detail::ChipSource<Bmp280Chip<::BMP280Minimal>>;

template <class D>
struct Bmp384Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_HPA},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.pressure();
        v[1] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Bmp384Source = ps_detail::ChipSource<Bmp384Chip<::BMP384Minimal>>;

template <class D>
struct Lps28dfwChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_HPA},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.read_pressure();
        v[1] = d.read_temperature();
        return ErrorCode::NONE;
    }
};
using Lps28dfwSource = ps_detail::ChipSource<Lps28dfwChip<::LPS28DFWMinimal>>;

template <class D>
struct Mpl115a2Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.read_pressure();
        v[1] = d.read_temperature();
        return ErrorCode::NONE;
    }
};
using Mpl115a2Source = ps_detail::ChipSource<Mpl115a2Chip<::MPL115A2Minimal>>;

template <class D>
struct Mpl3115a2Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[0], v[1])) return ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Mpl3115a2Source = ps_detail::ChipSource<Mpl3115a2Chip<::MPL3115A2Minimal>>;

template <class D>
struct Ms5607Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[1], v[0])) return ErrorCode::BUS;  // the driver returns temperature first
        return ErrorCode::NONE;
    }
};
using Ms5607Source = ps_detail::ChipSource<Ms5607Chip<::MS5607Minimal>>;

template <class D>
struct Ms5611Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[1], v[0])) return ErrorCode::BUS;  // the driver returns temperature first
        return ErrorCode::NONE;
    }
};
using Ms5611Source = ps_detail::ChipSource<Ms5611Chip<::MS5611Minimal>>;

template <class D>
struct Spl06Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::PRESSURE, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (!d.read(v[1], v[0])) return ErrorCode::BUS;  // the driver returns temperature first
        return ErrorCode::NONE;
    }
};
using Spl06Source = ps_detail::ChipSource<Spl06Chip<::SPL06Minimal>>;

}  // namespace pressure
}  // namespace adapters
}  // namespace periph_sensors
