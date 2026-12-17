/** @file
 *  Filter interface and the Minimal-stage filters, Ema and Median. See specs/filters.md.
 */
#pragma once
#include "source.h"

namespace periph_sensors {

class Filter;

/** A ScalarSource with a filter applied. Filter and source must outlive it. */
class Filtered : public ScalarSource {
public:
    Filtered(Filter& filter, ScalarSource& source) : filter_(&filter), source_(&source) {}

    inline Reading read() override;
    QuantityChannel quantity_at(size_t i) const override { return source_->quantity_at(i); }
    void trigger() override { source_->trigger(); }
    bool is_ready() override { return source_->is_ready(); }
    double min_interval() const override { return source_->min_interval(); }
    void close() override { source_->close(); }

private:
    Filter* filter_;
    ScalarSource* source_;
    Reading out_;
    uint32_t t_ms_ = 0;
    bool have_ = false;
};

/** Base class of single-output filters. */
class Filter {
public:
    virtual ~Filter() = default;

    /** Consume one sample and return the output. NaN returns NaN, state untouched. */
    real update(real x, uint32_t t_ms) {
        if (x != x) return x;
        return step(x, t_ms);
    }

    /** Return to the initial state. */
    virtual void reset() = 0;

    /** True when the output of the last update() must be marked SUSPECT. */
    bool suspect() const { return suspect_; }

    /** Wrap a ScalarSource; the result is again a ScalarSource. */
    Filtered filter(ScalarSource& source) { return Filtered(*this, source); }

protected:
    virtual real step(real x, uint32_t t_ms) = 0;
    bool suspect_ = false;
};

inline Reading Filtered::read() {
    Reading r = source_->read();
    // A rate-limited source repeats its previous reading until min_interval() has
    // passed, recognisable by its t_ms. That is not a new sample.
    if (have_ && r.t_ms == t_ms_ && source_->min_interval() > 0) return out_;
    out_ = r;
    if (r.quality != Quality::ERROR) {
        real y = filter_->update(r.scalar(), r.t_ms);
        out_.value[0] = y;
        if (filter_->suspect() && y == y) out_.quality = worst(r.quality, Quality::SUSPECT);
    }
    t_ms_ = r.t_ms;
    have_ = true;
    return out_;
}

namespace detail {
/** Insertion sort; windows are small. */
template <typename T>
void sort(T* a, size_t n) {
    for (size_t i = 1; i < n; i++) {
        T v = a[i];
        size_t j = i;
        for (; j > 0 && v < a[j - 1]; j--) a[j] = a[j - 1];
        a[j] = v;
    }
}

/** Median of a sorted, non-empty array. */
inline real median_of_sorted(const real* a, size_t n) {
    return n % 2 ? a[n / 2] : (a[n / 2 - 1] + a[n / 2]) / 2;
}

/** Ring buffer of the last n <= Capacity samples. */
template <typename T, size_t Capacity>
class Window {
public:
    explicit Window(size_t n) : n_(n) {
        require(n >= 1 && n <= Capacity, "window size must be in 1..Capacity");
    }
    /** Store x; returns the slot it was written to. */
    size_t push(T x) {
        size_t slot = pos_;
        ring_[pos_] = x;
        pos_ = (pos_ + 1) % n_;
        if (count_ < n_) count_++;
        return slot;
    }
    void clear() { pos_ = count_ = 0; }
    size_t count() const { return count_; }
    T operator[](size_t i) const { return ring_[i]; }
    /** Slot of the oldest sample. */
    size_t oldest() const { return count_ == n_ ? pos_ : 0; }
    void copy_to(T* out) const {
        for (size_t i = 0; i < count_; i++) out[i] = ring_[i];
    }

private:
    T ring_[Capacity] = {};
    size_t n_;
    size_t pos_ = 0;
    size_t count_ = 0;
};
}  // namespace detail

/** Exponential moving average: y0 = x0, then y = y + alpha * (x - y). */
class Ema : public Filter {
public:
    /** @param alpha smoothing factor, 0 < alpha <= 1 */
    explicit Ema(real alpha) : alpha_(alpha) {
        detail::require(alpha > 0 && alpha <= 1, "alpha must be in (0, 1]");
    }
    void reset() override { started_ = false; }

protected:
    real step(real x, uint32_t) override {
        y_ = started_ ? y_ + alpha_ * (x - y_) : x;
        started_ = true;
        return y_;
    }

private:
    real alpha_;
    real y_ = 0;
    bool started_ = false;
};

/** Median of the last n samples (of the samples available while fewer have arrived).
 *  @tparam Capacity largest window; storage is part of the object */
template <size_t Capacity>
class Median : public Filter {
public:
    explicit Median(size_t n = Capacity) : w_(n) {}
    void reset() override { w_.clear(); }

protected:
    real step(real x, uint32_t) override {
        w_.push(x);
        real s[Capacity];
        w_.copy_to(s);
        detail::sort(s, w_.count());
        return detail::median_of_sorted(s, w_.count());
    }

private:
    detail::Window<real, Capacity> w_;
};

}  // namespace periph_sensors
