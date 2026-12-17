/** @file
 *  Full-stage filters, including rate changers and fixed-point variants. See specs/filters.md.
 */
#pragma once
#include "filters.h"

namespace periph_sensors {

/** Arithmetic mean of the last n samples. */
template <size_t Capacity>
class Mean : public Filter {
public:
    explicit Mean(size_t n = Capacity) : w_(n) {}
    void reset() override { w_.clear(); }

protected:
    real step(real x, uint32_t) override {
        w_.push(x);
        real sum = 0;
        for (size_t i = 0; i < w_.count(); i++) sum += w_[i];
        return sum / (real)w_.count();
    }

private:
    detail::Window<real, Capacity> w_;
};

/** Mean of the last n samples without the k lowest and k highest; the median while the
 *  window holds 2k samples or fewer. */
template <size_t Capacity>
class TrimmedMean : public Filter {
public:
    TrimmedMean(size_t n, size_t k) : w_(n), k_(k) {}
    void reset() override { w_.clear(); }

protected:
    real step(real x, uint32_t) override {
        w_.push(x);
        real s[Capacity];
        size_t c = w_.count();
        w_.copy_to(s);
        detail::sort(s, c);
        if (c <= 2 * k_) return detail::median_of_sorted(s, c);
        real sum = 0;
        for (size_t i = k_; i < c - k_; i++) sum += s[i];
        return sum / (real)(c - 2 * k_);
    }

private:
    detail::Window<real, Capacity> w_;
    size_t k_;
};

/** Replace outliers by the window median and mark them SUSPECT. */
template <size_t Capacity>
class Hampel : public Filter {
public:
    /** @param n window size
     *  @param n_sigma threshold in estimated standard deviations
     *  @param min_sigma lower bound of the estimate; about one step for quantised sensors */
    explicit Hampel(size_t n = Capacity, real n_sigma = 3, real min_sigma = 0)
        : w_(n), n_sigma_(n_sigma), min_sigma_(min_sigma) {
        detail::require(n_sigma >= 0 && min_sigma >= 0, "n_sigma and min_sigma must be >= 0");
    }
    void reset() override {
        w_.clear();
        suspect_ = false;
    }

protected:
    real step(real x, uint32_t) override {
        w_.push(x);
        real s[Capacity];
        size_t c = w_.count();
        w_.copy_to(s);
        detail::sort(s, c);
        real m = detail::median_of_sorted(s, c);
        for (size_t i = 0; i < c; i++) s[i] = s[i] < m ? m - s[i] : s[i] - m;
        detail::sort(s, c);
        real sigma = (real)1.4826 * detail::median_of_sorted(s, c);
        if (sigma < min_sigma_) sigma = min_sigma_;
        real dev = x < m ? m - x : x - m;
        suspect_ = c >= 3 && dev > n_sigma_ * sigma;
        return suspect_ ? m : x;
    }

private:
    detail::Window<real, Capacity> w_;
    real n_sigma_;
    real min_sigma_;
};

/** Limit how fast the output follows the input. */
class RateLimiter : public Filter {
public:
    /** @param max_rate largest change of the output per second, >= 0 */
    explicit RateLimiter(real max_rate) : rate_(max_rate) {
        detail::require(max_rate >= 0, "max_rate must be >= 0");
    }
    void reset() override { started_ = false; }

protected:
    real step(real x, uint32_t t_ms) override {
        if (!started_) {
            y_ = x;
            started_ = true;
        } else {
            int32_t dt = ticks_diff(t_ms, t_);
            if (dt < 0) dt = 0;
            real limit = rate_ * (real)dt / 1000;
            real d = x - y_;
            if (d > limit) d = limit;
            if (d < -limit) d = -limit;
            y_ += d;
        }
        t_ = t_ms;
        return y_;
    }

private:
    real rate_;
    real y_ = 0;
    uint32_t t_ = 0;
    bool started_ = false;
};

/** Hold the output until the input differs from it by more than width (>= 0). */
class Deadband : public Filter {
public:
    explicit Deadband(real width) : width_(width) {
        detail::require(width >= 0, "width must be >= 0");
    }
    void reset() override { started_ = false; }

protected:
    real step(real x, uint32_t) override {
        real d = x < y_ ? y_ - x : x - y_;
        if (!started_ || d > width_) y_ = x;
        started_ = true;
        return y_;
    }

private:
    real width_;
    real y_ = 0;
    bool started_ = false;
};

/** Two-level switch: 1 at or above high, 0 at or below low, unchanged in between. */
class Hysteresis : public Filter {
public:
    Hysteresis(real low, real high) : low_(low), high_(high) {
        detail::require(low <= high, "low must be <= high");
    }
    void reset() override { state_ = -1; }

protected:
    real step(real x, uint32_t) override {
        if (x >= high_)
            state_ = 1;
        else if (x <= low_ || state_ < 0)
            state_ = 0;
        return (real)state_;
    }

private:
    real low_;
    real high_;
    int8_t state_ = -1;
};

/** Running statistics (Welford). The output is the input. */
class Stats : public Filter {
public:
    uint32_t count() const { return count_; }
    real mean() const { return origin_ + mean_; }
    /** Sample variance (n - 1); 0 for fewer than 2 samples. */
    real variance() const { return count_ > 1 ? m2_ / (real)(count_ - 1) : 0; }
    /** NaN before the first sample. */
    real min() const { return min_; }
    /** NaN before the first sample. */
    real max() const { return max_; }

    void reset() override {
        count_ = 0;
        origin_ = mean_ = m2_ = 0;
        min_ = max_ = (real)NAN;
    }

protected:
    real step(real x, uint32_t) override {
        // Accumulated relative to the first sample: in float32 the variance of values
        // with a large offset (pressure in Pa) would otherwise drown in rounding.
        if (count_ == 0) origin_ = x;
        count_++;
        real v = x - origin_;
        real d = v - mean_;
        mean_ += d / (real)count_;
        m2_ += d * (v - mean_);
        if (count_ == 1 || x < min_) min_ = x;
        if (count_ == 1 || x > max_) max_ = x;
        return x;
    }

private:
    uint32_t count_ = 0;
    real origin_ = 0;
    real mean_ = 0;  // relative to origin_
    real m2_ = 0;
    real min_ = (real)NAN;
    real max_ = (real)NAN;
};

/** Least-squares slope, per second, of the last n samples. */
template <size_t Capacity>
class Trend : public Filter {
public:
    explicit Trend(size_t n = Capacity) : w_(n) {}
    void reset() override { w_.clear(); }

protected:
    real step(real x, uint32_t t_ms) override {
        times_[w_.push(x)] = t_ms;
        size_t c = w_.count();
        if (c < 2) return 0;
        uint32_t oldest = times_[w_.oldest()];
        real mt = 0, mx = 0;
        for (size_t i = 0; i < c; i++) {
            mt += (real)ticks_diff(times_[i], oldest) / 1000;
            mx += w_[i];
        }
        mt /= (real)c;
        mx /= (real)c;
        real num = 0, den = 0;
        for (size_t i = 0; i < c; i++) {
            real dt = (real)ticks_diff(times_[i], oldest) / 1000 - mt;
            num += dt * (w_[i] - mx);
            den += dt * dt;
        }
        return den != 0 ? num / den : 0;
    }

private:
    detail::Window<real, Capacity> w_;
    uint32_t times_[Capacity] = {};
};

// --- Rate changers -----------------------------------------------------------------------

/** One output of a rate changer. */
struct Sample {
    uint32_t t_ms;
    real x;
    Quality quality;
};

class RateChanger;

/** A ScalarSource with a rate changer applied. Both arguments must outlive it. */
class RateChanged : public ScalarSource {
public:
    RateChanged(RateChanger& filter, ScalarSource& source) : filter_(&filter), source_(&source) {}

    inline Reading read() override;
    QuantityChannel quantity_at(size_t i) const override { return source_->quantity_at(i); }
    void trigger() override { source_->trigger(); }
    bool is_ready() override { return source_->is_ready(); }
    double min_interval() const override { return source_->min_interval(); }
    void close() override { source_->close(); }

private:
    RateChanger* filter_;
    ScalarSource* source_;
    Reading out_;
    uint32_t t_ms_ = 0;
    bool have_ = false;
};

/** Base of filters that emit zero or more samples per input. Outputs are computed on
 *  demand: feed a sample with update(), then call next() until it returns false. */
class RateChanger {
public:
    virtual ~RateChanger() = default;

    /** Consume one sample. NaN is ignored. Drain next() before the following update(). */
    void update(real x, uint32_t t_ms, Quality quality = Quality::OK) {
        if (x == x) feed(x, t_ms, quality);
    }
    /** Take the oldest pending output; false if there is none. */
    virtual bool next(Sample& out) = 0;
    virtual void reset() = 0;

    /** Wrap a ScalarSource; the result is again a ScalarSource. */
    RateChanged filter(ScalarSource& source) { return RateChanged(*this, source); }

protected:
    virtual void feed(real x, uint32_t t_ms, Quality quality) = 0;
};

inline Reading RateChanged::read() {
    Sample s;
    if (!filter_->next(s)) {
        Reading r = source_->read();
        if (have_ && r.t_ms == t_ms_ && source_->min_interval() > 0) return out_;
        t_ms_ = r.t_ms;
        have_ = true;
        if (r.quality == Quality::ERROR) {
            out_ = r;
            return out_;
        }
        filter_->update(r.scalar(), r.t_ms, r.quality);
        if (!filter_->next(s)) {
            QuantityChannel qc = source_->quantity_at(0);
            out_ = Reading::failure(qc.quantity, r.t_ms, qc.channel, ErrorCode::NOT_READY);
            return out_;
        }
    }
    QuantityChannel qc = source_->quantity_at(0);
    out_ = Reading::of(s.x, qc.quantity, s.t_ms, qc.channel, s.quality);
    return out_;
}

/** Emit the mean of every m samples, stamped with the time of the newest. */
class Decimate : public RateChanger {
public:
    explicit Decimate(uint32_t m) : m_(m) { detail::require(m >= 1, "m must be >= 1"); }

    bool next(Sample& out) override {
        if (!ready_) return false;
        out = out_;
        ready_ = false;
        return true;
    }
    void reset() override {
        sum_ = 0;
        count_ = 0;
        quality_ = Quality::OK;
        ready_ = false;
    }

protected:
    void feed(real x, uint32_t t_ms, Quality quality) override {
        sum_ += x;
        count_++;
        quality_ = worst(quality_, quality);
        if (count_ == m_) {
            out_ = Sample{t_ms, sum_ / (real)m_, quality_};
            ready_ = true;
            sum_ = 0;
            count_ = 0;
            quality_ = Quality::OK;
        }
    }

private:
    uint32_t m_;
    real sum_ = 0;
    uint32_t count_ = 0;
    Quality quality_ = Quality::OK;
    bool ready_ = false;
    Sample out_{};
};

/** Linear interpolation onto a fixed grid that starts at the first sample. */
class Resample : public RateChanger {
public:
    explicit Resample(int32_t period_ms) : period_(period_ms) {
        detail::require(period_ms >= 1, "period_ms must be >= 1");
    }

    bool next(Sample& out) override {
        if (first_) {
            first_ = false;
            out = cur_;
            return true;
        }
        if (samples_ < 2 || ticks_diff(due_, cur_.t_ms) > 0) return false;
        int32_t span = ticks_diff(cur_.t_ms, prev_.t_ms);
        real y = span == 0 ? cur_.x
                           : prev_.x + (cur_.x - prev_.x) * (real)ticks_diff(due_, prev_.t_ms) /
                                           (real)span;
        out = Sample{due_, y, worst(prev_.quality, cur_.quality)};
        due_ = ticks_add(due_, period_);
        return true;
    }
    void reset() override {
        first_ = false;
        samples_ = 0;
    }

protected:
    void feed(real x, uint32_t t_ms, Quality quality) override {
        if (samples_ == 0) {
            first_ = true;
            due_ = ticks_add(t_ms, period_);
        }
        prev_ = cur_;
        cur_ = Sample{t_ms, x, quality};
        if (samples_ < 2) samples_++;
    }

private:
    int32_t period_;
    uint32_t due_ = 0;
    Sample prev_{};
    Sample cur_{};
    uint8_t samples_ = 0;
    bool first_ = false;
};

// --- Fixed point -------------------------------------------------------------------------
// Samples are int32 in a caller-chosen unit (for example mK). No floating point is used.

namespace detail {
/** floor(a / b) for b > 0. */
inline int64_t floor_div(int64_t a, int64_t b) {
    int64_t q = a / b;
    return (a % b != 0 && a < 0) ? q - 1 : q;
}
}  // namespace detail

/** Integer EMA. alpha_q15 is alpha in Q15, 1..32768. */
class EmaFixed {
public:
    explicit EmaFixed(int32_t alpha_q15) : alpha_(alpha_q15) {
        detail::require(alpha_q15 >= 1 && alpha_q15 <= 32768, "alpha_q15 must be in 1..32768");
    }
    int32_t update(int32_t x, uint32_t /*t_ms*/) {
        int64_t xs = (int64_t)x * 32768;
        if (!started_)
            s_ = xs;
        else
            s_ += detail::floor_div(alpha_ * (xs - s_), 32768);
        started_ = true;
        return (int32_t)detail::floor_div(s_ + 16384, 32768);
    }
    void reset() { started_ = false; }

private:
    int64_t alpha_;
    int64_t s_ = 0;
    bool started_ = false;
};

/** Integer mean of the last n samples, halves rounded up. */
template <size_t Capacity>
class MeanFixed {
public:
    explicit MeanFixed(size_t n = Capacity) : w_(n) {}
    int32_t update(int32_t x, uint32_t /*t_ms*/) {
        w_.push(x);
        int64_t sum = 0, c = (int64_t)w_.count();
        for (size_t i = 0; i < w_.count(); i++) sum += w_[i];
        return (int32_t)detail::floor_div(2 * sum + c, 2 * c);
    }
    void reset() { w_.clear(); }

private:
    detail::Window<int32_t, Capacity> w_;
};

/** Integer median of the last n samples; an even count rounds the middle mean half up. */
template <size_t Capacity>
class MedianFixed {
public:
    explicit MedianFixed(size_t n = Capacity) : w_(n) {}
    int32_t update(int32_t x, uint32_t /*t_ms*/) {
        w_.push(x);
        int32_t s[Capacity];
        size_t c = w_.count();
        w_.copy_to(s);
        detail::sort(s, c);
        if (c % 2) return s[c / 2];
        return (int32_t)detail::floor_div((int64_t)s[c / 2 - 1] + s[c / 2] + 1, 2);
    }
    void reset() { w_.clear(); }

private:
    detail::Window<int32_t, Capacity> w_;
};

/** Integer rate limiter. max_rate is in sample units per second. */
class RateLimiterFixed {
public:
    explicit RateLimiterFixed(int32_t max_rate) : rate_(max_rate) {
        detail::require(max_rate >= 0, "max_rate must be >= 0");
    }
    int32_t update(int32_t x, uint32_t t_ms) {
        if (!started_) {
            y_ = x;
            started_ = true;
        } else {
            int32_t dt = ticks_diff(t_ms, t_);
            if (dt < 0) dt = 0;
            int64_t limit = (int64_t)rate_ * dt / 1000;
            int64_t d = (int64_t)x - y_;
            if (d > limit) d = limit;
            if (d < -limit) d = -limit;
            y_ = (int32_t)(y_ + d);
        }
        t_ = t_ms;
        return y_;
    }
    void reset() { started_ = false; }

private:
    int32_t rate_;
    int32_t y_ = 0;
    uint32_t t_ = 0;
    bool started_ = false;
};

/** Integer deadband. */
class DeadbandFixed {
public:
    explicit DeadbandFixed(int32_t width) : width_(width) {
        detail::require(width >= 0, "width must be >= 0");
    }
    int32_t update(int32_t x, uint32_t /*t_ms*/) {
        int64_t d = (int64_t)x - y_;
        if (d < 0) d = -d;
        if (!started_ || d > width_) y_ = x;
        started_ = true;
        return y_;
    }
    void reset() { started_ = false; }

private:
    int32_t width_;
    int32_t y_ = 0;
    bool started_ = false;
};

}  // namespace periph_sensors
