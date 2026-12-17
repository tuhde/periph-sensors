/** @file
 *  Sources for the periph temperature chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"
#include "../source_full.h"

class LM75BMinimal;
class MCP9808Minimal;
class STDS75Minimal;
class TMP102Minimal;
class TMP117Minimal;
class MLX90614Minimal;
class Mlx90632Minimal;
class TMP007Minimal;
class Mlx90640Minimal;

namespace periph_sensors {
namespace adapters {
namespace temperature {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Lm75bChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readTemperature();
        return ErrorCode::NONE;
    }
};
using Lm75bSource = ps_detail::ChipSource<Lm75bChip<::LM75BMinimal>>;

template <class D>
struct Mcp9808Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readTemperature();
        return ErrorCode::NONE;
    }
};
using Mcp9808Source = ps_detail::ChipSource<Mcp9808Chip<::MCP9808Minimal>>;

template <class D>
struct Stds75Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readTemperature();
        return ErrorCode::NONE;
    }
};
using Stds75Source = ps_detail::ChipSource<Stds75Chip<::STDS75Minimal>>;

template <class D>
struct Tmp102Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readTemperature();
        return ErrorCode::NONE;
    }
};
using Tmp102Source = ps_detail::ChipSource<Tmp102Chip<::TMP102Minimal>>;

template <class D>
struct Tmp117Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readTemperature();
        return ErrorCode::NONE;
    }
};
using Tmp117Source = ps_detail::ChipSource<Tmp117Chip<::TMP117Minimal>>;

template <class D>
struct Mlx90614Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 1;
    static constexpr bool self_checked = true;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "object", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.readObjectTemperature();
        typedef decltype(d.lastError()) E;
        if (v[0] != v[0]) return d.lastError() == E::ERROR_FLAG ? ErrorCode::RANGE : ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};
using Mlx90614Source = ps_detail::ChipSource<Mlx90614Chip<::MLX90614Minimal>>;

template <class D>
struct Mlx90632Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "object", PERIPH_SENSORS_C},
                                              {Quantity::TEMPERATURE, "ambient", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        if (d.read(v[0], v[1])) return ErrorCode::NONE;
        typedef decltype(d.lastError()) E;
        return d.lastError() == E::TIMEOUT ? ErrorCode::TIMEOUT : ErrorCode::BUS;
    }
};
using Mlx90632Source = ps_detail::ChipSource<Mlx90632Chip<::Mlx90632Minimal>>;

template <class D>
struct Tmp007Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::TEMPERATURE, "object", PERIPH_SENSORS_C},
                                              {Quantity::TEMPERATURE, "die", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        v[0] = d.objectTemperature();
        v[1] = d.dieTemperature();
        return ErrorCode::NONE;
    }
};
using Tmp007Source = ps_detail::ChipSource<Tmp007Chip<::TMP007Minimal>>;

template <class D>
struct Mlx90640Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 2;
    static constexpr bool self_checked = true;
    static constexpr bool init_checked = true;
    static constexpr size_t WIDTH = 32;
    static constexpr size_t HEIGHT = 24;
    struct State {
        float frame[WIDTH * HEIGHT];  ///< last image in K
    };
    static void start(State&, uint32_t) {}
    static bool init(D& d) { return d.init(); }
    static void finish(State& s, Reading* out) {
        out[0].image = s.frame;
        out[0].image_size = WIDTH * HEIGHT;
    }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {
            {Quantity::TEMPERATURE, "object", (real)1, (real)0},
            {Quantity::TEMPERATURE, "ambient", PERIPH_SENSORS_C}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        typedef decltype(d.lastError()) E;
        float* frame = ctx.state.frame;
        if (!d.readFrame(frame))
            return d.lastError() == E::TIMEOUT ? ErrorCode::TIMEOUT : ErrorCode::BUS;
        for (size_t i = 0; i < WIDTH * HEIGHT; i++) frame[i] += 273.15f;  // NaN stays NaN
        v[0] = 0;
        v[1] = d.readAmbient();
        if (v[1] != v[1])
            return d.lastError() == E::TIMEOUT ? ErrorCode::TIMEOUT : ErrorCode::BUS;
        return ErrorCode::NONE;
    }
};

/** MLX90640: a 32x24 thermal image on channel "object" and a scalar "ambient". The image
 *  is read through image(); its pixels are in K and failed pixels are NaN. */
template <class D>
class Mlx90640SourceFor : public ps_detail::ChipSource<Mlx90640Chip<D>> {
    typedef ps_detail::ChipSource<Mlx90640Chip<D>> Base;

public:
    using Base::Base;

    /** The "object" channel. The source must outlive it. */
    class Image : public ImageSource {
    public:
        explicit Image(Sensor& sensor) : sensor_(&sensor) {}
        Reading read() override { return sensor_->read_at(0); }
        size_t width() const override { return 32; }
        size_t height() const override { return 24; }
        QuantityChannel quantity_at(size_t) const override { return sensor_->quantity_at(0); }
        void trigger() override { sensor_->trigger(); }
        bool is_ready() override { return sensor_->is_ready(); }
        double min_interval() const override { return sensor_->min_interval(); }
        void close() override { sensor_->close(); }

    private:
        Sensor* sensor_;
    };
    Image image() { return Image(*this); }

    /** A scalar channel; only "ambient" is one. */
    ScalarChannel channel(Quantity quantity, const char* name = "") {
        ::periph_sensors::detail::require(strcmp(name, "object") != 0,
                                          "object is an image: use image()");
        return Base::channel(quantity, name);
    }
};
using Mlx90640Source = Mlx90640SourceFor<::Mlx90640Minimal>;

}  // namespace temperature
}  // namespace adapters
}  // namespace periph_sensors
