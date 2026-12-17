/** @file
 *  StuckDetector (Full stage). See specs/errors.md.
 */
#pragma once
#include "filters.h"

namespace periph_sensors {

/** Wraps a ScalarSource and marks readings SUSPECT while the last n non-error values lie
 *  within epsilon of each other. The source must outlive the detector. */
template <size_t Capacity>
class StuckDetector : public ScalarSource {
public:
    /** @param n number of values that must agree, 2..Capacity
     *  @param epsilon largest spread (max - min) that still counts as stuck, >= 0 */
    explicit StuckDetector(ScalarSource& source, size_t n = Capacity, real epsilon = 0)
        : source_(&source), w_(n), n_(n), epsilon_(epsilon) {
        detail::require(n >= 2, "n must be >= 2");
        detail::require(epsilon >= 0, "epsilon must be >= 0");
    }

    Reading read() override {
        Reading r = source_->read();
        if (have_ && r.t_ms == out_.t_ms && source_->min_interval() > 0) return out_;
        out_ = r;
        have_ = true;
        if (r.quality != Quality::ERROR && r.scalar() == r.scalar()) {
            w_.push(r.scalar());
            if (w_.count() == n_) {
                real lo = w_[0], hi = w_[0];
                for (size_t i = 1; i < n_; i++) {
                    if (w_[i] < lo) lo = w_[i];
                    if (w_[i] > hi) hi = w_[i];
                }
                if (hi - lo <= epsilon_) out_.quality = worst(r.quality, Quality::SUSPECT);
            }
        }
        return out_;
    }

    QuantityChannel quantity_at(size_t i) const override { return source_->quantity_at(i); }
    void trigger() override { source_->trigger(); }
    bool is_ready() override { return source_->is_ready(); }
    double min_interval() const override { return source_->min_interval(); }
    void close() override { source_->close(); }

private:
    ScalarSource* source_;
    detail::Window<real, Capacity> w_;
    size_t n_;
    real epsilon_;
    Reading out_;
    bool have_ = false;
};

}  // namespace periph_sensors
