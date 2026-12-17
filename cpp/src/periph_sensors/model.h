/** @file
 *  Quantities, readings, quality flags, time helpers and display unit helpers.
 *  See specs/data_model.md.
 */
#pragma once
#include <math.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>

#if defined(ARDUINO)
#include <Arduino.h>
#elif defined(ESP_PLATFORM)
#include <esp_timer.h>
#include <freertos/FreeRTOS.h>
#include <freertos/task.h>
#elif defined(__ZEPHYR__)
#include <zephyr/kernel.h>
#elif defined(__linux__) || defined(__APPLE__)
#include <time.h>
#elif __has_include(<pico/time.h>)
#include <pico/time.h>
#elif __has_include(<stm32f4xx_hal.h>)
#include <stm32f4xx_hal.h>
#endif

#if defined(__cpp_exceptions)
#include <stdexcept>
#else
#include <stdlib.h>
#endif

namespace periph_sensors {

/** Type of all measured values: double, or float with PERIPH_SENSORS_FLOAT32 defined. */
#ifdef PERIPH_SENSORS_FLOAT32
typedef float real;
#else
typedef double real;
#endif

namespace detail {
/** Reject a wrong argument: throws std::invalid_argument, or aborts without exceptions. */
inline void require(bool condition, const char* message) {
    if (condition) return;
#if defined(__cpp_exceptions)
    throw std::invalid_argument(message);
#else
    (void)message;
    abort();
#endif
}
}  // namespace detail

/** Physical quantities. Values are always in the SI unit given here. */
enum class Quantity : uint8_t {
    TEMPERATURE,    ///< K
    HUMIDITY_REL,   ///< ratio 0..1
    PRESSURE,       ///< Pa
    ILLUMINANCE,    ///< lx
    IRRADIANCE,     ///< W/m²
    ACCELERATION,   ///< m/s², vector
    ANGULAR_RATE,   ///< rad/s, vector
    MAGNETIC_FLUX,  ///< T, vector
    DISTANCE,       ///< m
    VOLTAGE,        ///< V
    CURRENT,        ///< A
    POWER,          ///< W
    ENERGY,         ///< J
    CO2,            ///< mol/mol
    TVOC,           ///< mol/mol
    TVOC_MASS,      ///< kg/m³
    PM_MASS,        ///< kg/m³
    CHARGE_STATE    ///< ratio 0..1
};

/** True for the quantities whose value is a 3-vector. */
constexpr bool is_vector(Quantity q) {
    return q == Quantity::ACCELERATION || q == Quantity::ANGULAR_RATE ||
           q == Quantity::MAGNETIC_FLUX;
}

/** Quality of a reading, ordered from best to worst. */
enum class Quality : uint8_t { OK, SUSPECT, STALE, ERROR };

/** The worse of two qualities. */
constexpr Quality worst(Quality a, Quality b) { return a < b ? b : a; }

/** Uniform error codes (specs/errors.md). NONE means "no error". */
enum class ErrorCode : uint8_t { NONE, NOT_READY, TIMEOUT, BUS, RANGE, NOT_SUPPORTED };

/** One entry of Source::quantity_at(). */
struct QuantityChannel {
    Quantity quantity;
    const char* channel;
};

/** One measured value. */
struct Reading {
    /** Scalar value in value[0], or x, y, z. NaN when quality is ERROR. Not used by images. */
    real value[3] = {0, 0, 0};
    /** Row-major pixels of an ImageSource reading, owned by the source; otherwise null. */
    const float* image = nullptr;
    size_t image_size = 0;
    Quantity quantity = Quantity::TEMPERATURE;
    /** Never null. Points to storage that outlives the reading (usually a literal). */
    const char* channel = "";
    uint32_t t_ms = 0;
    Quality quality = Quality::OK;
    ErrorCode error = ErrorCode::NONE;
    bool has_t_wall = false;
    bool has_uncertainty = false;
    double t_wall = 0;     ///< Unix time in s, valid if has_t_wall
    real uncertainty = 0;  ///< 1 sigma, valid if has_uncertainty

    /** The value of a scalar reading. */
    real scalar() const { return value[0]; }
    real x() const { return value[0]; }
    real y() const { return value[1]; }
    real z() const { return value[2]; }

    static Reading of(real v, Quantity q, uint32_t t, const char* ch = "",
                      Quality quality = Quality::OK) {
        Reading r;
        r.value[0] = v;
        r.quantity = q;
        r.t_ms = t;
        r.channel = ch;
        r.quality = quality;
        return r;
    }

    static Reading failure(Quantity q, uint32_t t, const char* ch, ErrorCode code) {
        Reading r = of((real)NAN, q, t, ch, Quality::ERROR);
        r.value[1] = r.value[2] = (real)NAN;
        r.error = code;
        return r;
    }
};

/** Current monotonic time in ms. Wraps with period 2^32. */
inline uint32_t ticks_ms() {
#if defined(ARDUINO)
    return (uint32_t)::millis();
#elif defined(ESP_PLATFORM)
    return (uint32_t)(esp_timer_get_time() / 1000);
#elif defined(__ZEPHYR__)
    return k_uptime_get_32();
#elif defined(__linux__) || defined(__APPLE__)
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (uint32_t)((uint64_t)ts.tv_sec * 1000u + (uint64_t)ts.tv_nsec / 1000000u);
#elif __has_include(<pico/time.h>)
    return to_ms_since_boot(get_absolute_time());
#elif __has_include(<stm32f4xx_hal.h>)
    return HAL_GetTick();
#else
    return 0;  // Unknown platform: pass a Clock explicitly.
#endif
}

/** t shifted by ms, wrapped to 2^32. */
constexpr uint32_t ticks_add(uint32_t t, int32_t ms) { return t + (uint32_t)ms; }

/** Signed a - b. Valid while the true difference is in [-2^31, 2^31) ms. */
constexpr int32_t ticks_diff(uint32_t a, uint32_t b) { return (int32_t)(a - b); }

/** Block for ms milliseconds, using the platform's sleep. */
inline void sleep_ms(uint32_t ms) {
#if defined(ARDUINO)
    ::delay(ms);
#elif defined(ESP_PLATFORM)
    vTaskDelay(pdMS_TO_TICKS(ms) > 0 ? pdMS_TO_TICKS(ms) : 1);
#elif defined(__ZEPHYR__)
    k_sleep(K_MSEC(ms));
#elif defined(__linux__) || defined(__APPLE__)
    struct timespec ts = {(time_t)(ms / 1000), (long)(ms % 1000) * 1000000L};
    nanosleep(&ts, nullptr);
#elif __has_include(<pico/time.h>)
    ::sleep_ms(ms);
#elif __has_include(<stm32f4xx_hal.h>)
    HAL_Delay(ms);
#else
    (void)ms;  // Unknown platform: pass a Sleep explicitly.
#endif
}

/** Injectable clock: returns ms in the domain of ticks_ms(). */
struct Clock {
    uint32_t (*fn)(void* ctx);
    void* ctx;
    uint32_t operator()() const { return fn(ctx); }
    static Clock system() {
        return Clock{[](void*) { return periph_sensors::ticks_ms(); }, nullptr};
    }
};

/** Injectable sleep: blocks for an integer number of ms. */
struct Sleep {
    void (*fn)(void* ctx, uint32_t ms);
    void* ctx;
    void operator()(uint32_t ms) const { fn(ctx, ms); }
    static Sleep system() {
        return Sleep{[](void*, uint32_t ms) { periph_sensors::sleep_ms(ms); }, nullptr};
    }
};

// Display helpers. Stored values are never converted.
constexpr real celsius(real k) { return k - (real)273.15; }
constexpr real kelvin(real c) { return c + (real)273.15; }
constexpr real percent(real ratio) { return ratio * 100; }
constexpr real hectopascal(real pa) { return pa / 100; }
constexpr real ppm(real ratio) { return ratio * (real)1e6; }
constexpr real ppb(real ratio) { return ratio * (real)1e9; }
constexpr real ug_per_m3(real kg_m3) { return kg_m3 * (real)1e9; }

}  // namespace periph_sensors
