/** @file
 *  Minimal-stage composite: Poller. See specs/composite.md.
 */
#pragma once
#include "source.h"

namespace periph_sensors {

namespace detail {
/** Period in ms. The absolute 0.001 ms keeps binary rounding from adding a whole millisecond. */
inline int32_t period_ms(double period_s, const Source& source) {
    require(period_s > 0, "period_s must be > 0");
    double s = period_s > source.min_interval() ? period_s : source.min_interval();
    double p = ceil(1000 * s - 0.001);
    require(p < 2147483648.0, "period_s is too long for a 32-bit millisecond clock");
    return p < 1 ? 1 : (int32_t)p;
}
}  // namespace detail

/** Reads a source at a fixed, drift-free period. All readings of a Sensor are returned
 *  one by one before the next slot starts. The source must outlive the poller. */
class Poller {
public:
    Poller(Source& source, double period_s, Clock clock = Clock::system(),
           Sleep sleep = Sleep::system())
        : source_(&source), clock_(clock), sleep_(sleep), p_(detail::period_ms(period_s, source)) {}

    /** The next reading; waits for the next slot when the current one is used up. */
    Reading next() {
        while (index_ == count_) {
            wait();
            count_ = source_->read_all(buffer_, MAX_READINGS);
            index_ = 0;
        }
        return buffer_[index_++];
    }

private:
    void wait() {
        if (!started_) {
            due_ = clock_();
            started_ = true;
            return;
        }
        due_ = ticks_add(due_, p_);
        int32_t late = ticks_diff(clock_(), due_);
        if (late < 0)
            sleep_((uint32_t)-late);
        else if (late >= p_)
            due_ = ticks_add(due_, (late / p_) * p_);
    }

    Source* source_;
    Clock clock_;
    Sleep sleep_;
    int32_t p_;
    uint32_t due_ = 0;
    bool started_ = false;
    Reading buffer_[MAX_READINGS];
    size_t index_ = 0;
    size_t count_ = 0;
};

}  // namespace periph_sensors
