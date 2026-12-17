/** @file
 *  Source interfaces, the Sensor base classes and the mock source.
 *  See specs/source_interface.md.
 */
#pragma once
#include "errors.h"

namespace periph_sensors {

/** Largest number of readings one source delivers per measurement. */
constexpr size_t MAX_READINGS = 10;

/** What every source has in common. */
class Source {
public:
    virtual ~Source() = default;

    /** Number of (quantity, channel) pairs a measurement delivers. */
    virtual size_t quantity_count() const = 0;
    /** The i-th pair, i < quantity_count(). */
    virtual QuantityChannel quantity_at(size_t i) const = 0;
    /** Read into out, in the order of quantity_at(); returns the number written (<= capacity).
     *  Measurement failures give ERROR readings. */
    virtual size_t read_all(Reading* out, size_t capacity) = 0;

    /** Start a measurement. No-op by default. */
    virtual void trigger() {}
    /** True if a read would not wait. */
    virtual bool is_ready() { return true; }
    /** Shortest time between two measurements in seconds; 0 if unrestricted. */
    virtual double min_interval() const { return 0; }
    /** Release the source. Does not close the connection. */
    virtual void close() {}
};

/** A source whose read() returns a single scalar Reading. */
class ScalarSource : public Source {
public:
    virtual Reading read() = 0;

    size_t quantity_count() const override { return 1; }
    size_t read_all(Reading* out, size_t capacity) override {
        if (capacity == 0) return 0;
        out[0] = read();
        return 1;
    }
};

class Sensor;

/** One scalar channel of a Sensor. The sensor must outlive it. */
class ScalarChannel : public ScalarSource {
public:
    ScalarChannel(Sensor& sensor, size_t index) : sensor_(&sensor), index_(index) {}

    inline Reading read() override;
    inline QuantityChannel quantity_at(size_t) const override;
    inline void trigger() override;
    inline bool is_ready() override;
    inline double min_interval() const override;
    inline void close() override;

private:
    Sensor* sensor_;
    size_t index_;
};

/** A device that delivers one or more readings per measurement. */
class Sensor : public Source {
public:
    /** The i-th reading, measuring first if a measurement is needed. */
    virtual Reading read_at(size_t i) = 0;

    /** Alias of read_all(), the spec's read(). */
    size_t read(Reading* out, size_t capacity) { return read_all(out, capacity); }

    /** Index of a (quantity, channel) pair, or quantity_count() if it is not provided. */
    size_t find(Quantity quantity, const char* channel = "") const {
        size_t n = quantity_count();
        for (size_t i = 0; i < n; i++) {
            QuantityChannel qc = quantity_at(i);
            if (qc.quantity == quantity && strcmp(qc.channel, channel) == 0) return i;
        }
        return n;
    }

    /** A source for one scalar (quantity, channel). Raises if the sensor does not provide it.
     *  Vector quantities: vector_channel() in source_full.h. */
    ScalarChannel channel(Quantity quantity, const char* channel = "") {
        size_t i = find(quantity, channel);
        detail::require(i < quantity_count(), "sensor does not provide this channel");
        detail::require(!is_vector(quantity), "vector quantity: use vector_channel()");
        return ScalarChannel(*this, i);
    }
};

inline Reading ScalarChannel::read() { return sensor_->read_at(index_); }
inline QuantityChannel ScalarChannel::quantity_at(size_t) const {
    return sensor_->quantity_at(index_);
}
inline void ScalarChannel::trigger() { sensor_->trigger(); }
inline bool ScalarChannel::is_ready() { return sensor_->is_ready(); }
inline double ScalarChannel::min_interval() const { return sensor_->min_interval(); }
inline void ScalarChannel::close() { sensor_->close(); }

/** Sensor with N readings per measurement that implements the min_interval() rule.
 *  Subclasses implement measure(). */
template <size_t N>
class CachedSensor : public Sensor {
    static_assert(N >= 1 && N <= MAX_READINGS, "1..MAX_READINGS readings per sensor");

public:
    explicit CachedSensor(Clock clock = Clock::system()) : clock_(clock) {}

    /** Replace the clock (ms in the domain of ticks_ms()). */
    virtual void set_clock(Clock clock) { clock_ = clock; }

    size_t read_all(Reading* out, size_t capacity) override {
        refresh();
        size_t n = quantity_count();
        if (n > capacity) n = capacity;
        for (size_t i = 0; i < n; i++) out[i] = last_[i];
        return n;
    }

    Reading read_at(size_t i) override {
        refresh();
        return last_[i];
    }

protected:
    /** Measure once: fill out[0..quantity_count()), all readings at t_ms. */
    virtual void measure(uint32_t t_ms, Reading* out) = 0;

    Clock clock_;

private:
    void refresh() {
        uint32_t now = clock_();
        if (measured_) {
            int32_t age = ticks_diff(now, last_t_);
            if (age >= 0 && age < min_interval() * 1000) return;
        }
        measure(now, last_);
        measured_ = true;
        last_t_ = now;
    }

    Reading last_[N];
    uint32_t last_t_ = 0;
    bool measured_ = false;
};

/** One entry of a MockSource: a value or an error. */
struct MockValue {
    real value;
    ErrorCode error;
    MockValue(double v) : value((real)v), error(ErrorCode::NONE) {}
    MockValue(ErrorCode e) : value((real)NAN), error(e) {}
};

/** A ScalarSource that replays given values, with a caller-controlled clock.
 *  The values are not copied and must outlive the source. */
class MockSource : public ScalarSource {
public:
    MockSource(Quantity quantity, const MockValue* values, size_t count, const char* channel = "")
        : quantity_(quantity), channel_(channel), values_(values), count_(count) {}

    template <size_t N>
    MockSource(Quantity quantity, const MockValue (&values)[N], const char* channel = "")
        : MockSource(quantity, values, N, channel) {}

    /** Current clock value in ms; starts at 0. */
    uint32_t now() const { return now_; }

    /** Move the clock forward by ms >= 0; a negative value raises. */
    void advance(int32_t ms) {
        detail::require(ms >= 0, "ms must be >= 0");
        now_ = ticks_add(now_, ms);
    }

    QuantityChannel quantity_at(size_t) const override { return {quantity_, channel_}; }

    Reading read() override {
        if (index_ >= count_) return Reading::failure(quantity_, now_, channel_, ErrorCode::NOT_READY);
        const MockValue& v = values_[index_++];
        if (v.error != ErrorCode::NONE) return Reading::failure(quantity_, now_, channel_, v.error);
        return Reading::of(v.value, quantity_, now_, channel_);
    }

private:
    Quantity quantity_;
    const char* channel_;
    const MockValue* values_;
    size_t count_;
    size_t index_ = 0;
    uint32_t now_ = 0;
};

}  // namespace periph_sensors
