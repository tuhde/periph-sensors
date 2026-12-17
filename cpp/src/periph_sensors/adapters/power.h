/** @file
 *  Sources for the periph power chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class INA219Minimal;
class INA226Minimal;
class INA260Minimal;
class LTC4151Minimal;
class INA3221Minimal;
class ADE7953Minimal;
class LM25066Minimal;
class AXP2101Minimal;
class LC709203FMinimal;
class Max17048Minimal;

namespace periph_sensors {
namespace adapters {
namespace power {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Ina219Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 4;
    static constexpr size_t VALUES = 4;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::VOLTAGE, "shunt", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        v[1] = d.shunt_voltage();
        v[2] = d.current();
        v[3] = d.power();
        return ErrorCode::NONE;
    }
};
using Ina219Source = ps_detail::ChipSource<Ina219Chip<::INA219Minimal>>;

template <class D>
struct Ina226Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 4;
    static constexpr size_t VALUES = 4;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::VOLTAGE, "shunt", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        v[1] = d.shunt_voltage();
        v[2] = d.current();
        v[3] = d.power();
        return ErrorCode::NONE;
    }
};
using Ina226Source = ps_detail::ChipSource<Ina226Chip<::INA226Minimal>>;

template <class D>
struct Ina260Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        v[1] = d.current();
        v[2] = d.power();
        return ErrorCode::NONE;
    }
};
using Ina260Source = ps_detail::ChipSource<Ina260Chip<::INA260Minimal>>;

template <class D>
struct Ltc4151Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        v[1] = d.current();
        v[2] = d.power();
        return ErrorCode::NONE;
    }
};
using Ltc4151Source = ps_detail::ChipSource<Ltc4151Chip<::LTC4151Minimal>>;

template <class D>
struct Ina3221Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 9;
    static constexpr size_t VALUES = 9;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "ch1", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "ch1", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "ch1", PERIPH_SENSORS_SI},
                                              {Quantity::VOLTAGE, "ch2", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "ch2", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "ch2", PERIPH_SENSORS_SI},
                                              {Quantity::VOLTAGE, "ch3", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "ch3", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "ch3", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        for (uint8_t ch = 1; ch <= 3; ch++) {
            *v++ = d.voltage(ch);
            *v++ = d.current(ch);
            *v++ = d.power(ch);
        }
        return ErrorCode::NONE;
    }
};
using Ina3221Source = ps_detail::ChipSource<Ina3221Chip<::INA3221Minimal>>;

template <class D>
struct Ade7953Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 4;
    static constexpr size_t VALUES = 4;
    /** Energy since construction of the source, in Wh. */
    struct State {
        double wh = 0;
    };
    static void start(State&, uint32_t) {}
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "", PERIPH_SENSORS_SI},
                                              {Quantity::ENERGY, "", PERIPH_SENSORS_WH}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        v[1] = d.current();
        v[2] = d.activePower();
        // Reading the energy clears the chip's accumulator, so it comes last and only on a working bus.
        if (ctx.bus_failed()) return ErrorCode::BUS;
        float wh = d.activeEnergy();
        if (ctx.bus_failed()) return ErrorCode::BUS;
        if (wh - wh == 0) {
            ctx.state.wh += wh;
            v[3] = (float)ctx.state.wh;
        } else {
            v[3] = wh;
        }
        return ErrorCode::NONE;
    }
};
using Ade7953Source = ps_detail::ChipSource<Ade7953Chip<::ADE7953Minimal>>;

template <class D>
struct Lm25066Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 5;
    static constexpr size_t VALUES = 5;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::VOLTAGE, "out", PERIPH_SENSORS_SI},
                                              {Quantity::CURRENT, "", PERIPH_SENSORS_SI},
                                              {Quantity::POWER, "", PERIPH_SENSORS_SI},
                                              {Quantity::TEMPERATURE, "internal", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage_in();
        v[1] = d.voltage_out();
        v[2] = d.current();
        v[3] = d.power();
        v[4] = d.temperature();
        return ErrorCode::NONE;
    }
};
using Lm25066Source = ps_detail::ChipSource<Lm25066Chip<::LM25066Minimal>>;

template <class D>
struct Axp2101Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::CHARGE_STATE, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.batteryVoltage();
        v[1] = d.batteryPercent();
        return ErrorCode::NONE;
    }
};
using Axp2101Source = ps_detail::ChipSource<Axp2101Chip<::AXP2101Minimal>>;

template <class D>
struct Lc709203fChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::CHARGE_STATE, "", PERIPH_SENSORS_PCT},
                                              {Quantity::TEMPERATURE, "cell", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        if (!d.valid()) return ErrorCode::BUS;
        v[1] = d.percent();
        if (!d.valid()) return ErrorCode::BUS;
        v[2] = d.temperature();
        return d.valid() ? ErrorCode::NONE : ErrorCode::BUS;
    }
};
using Lc709203fSource = ps_detail::ChipSource<Lc709203fChip<::LC709203FMinimal>>;

template <class D>
struct Max17048Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::VOLTAGE, "", PERIPH_SENSORS_SI},
                                              {Quantity::CHARGE_STATE, "", PERIPH_SENSORS_PCT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.voltage();
        v[1] = d.percent();
        return ErrorCode::NONE;
    }
};
using Max17048Source = ps_detail::ChipSource<Max17048Chip<::Max17048Minimal>>;

}  // namespace power
}  // namespace adapters
}  // namespace periph_sensors
