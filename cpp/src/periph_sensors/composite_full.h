/** @file
 *  Full-stage composites: RedundantSensor, DerivedSensor, Scheduler. See specs/composite.md.
 */
#pragma once
#include "filters.h"
#include "poller.h"

namespace periph_sensors {

namespace detail {

/** Forwarding of trigger / is_ready / min_interval / close to N inputs. */
template <size_t N>
class Combined : public ScalarSource {
    static_assert(N >= 1, "at least one source is required");

public:
    explicit Combined(ScalarSource* const (&sources)[N]) {
        for (size_t i = 0; i < N; i++) {
            require(sources[i] != nullptr, "source must not be null");
            sources_[i] = sources[i];
        }
    }

    void trigger() override {
        for (auto* s : sources_) s->trigger();
    }
    bool is_ready() override {
        for (auto* s : sources_)
            if (!s->is_ready()) return false;
        return true;
    }
    /** The slowest input: once it has passed, every input measures again. */
    double min_interval() const override {
        double m = 0;
        for (auto* s : sources_)
            if (s->min_interval() > m) m = s->min_interval();
        return m;
    }
    void close() override {
        for (auto* s : sources_) s->close();
    }

protected:
    ScalarSource* sources_[N];
};

inline uint32_t older(uint32_t a, uint32_t b) { return ticks_diff(b, a) < 0 ? b : a; }

}  // namespace detail

enum class Strategy : uint8_t { MEDIAN, MEAN, WEIGHTED };

/** Options of a RedundantSensor. The defaults are those of the spec. */
struct RedundantOptions {
    Strategy strategy = Strategy::MEDIAN;
    const real* weights = nullptr;    ///< one positive weight per source, for WEIGHTED; copied
    real max_deviation = (real)NAN;   ///< outlier threshold in the quantity's unit; NaN = none
    uint16_t fail_after = 3;          ///< consecutive bad reads before a source is excluded
    uint16_t recover_after = 3;       ///< consecutive good reads before it is readmitted
    double stale_after = NAN;         ///< largest accepted age of a reading in s; NaN = none
    Clock clock = Clock::system();    ///< in the domain of the readings' t_ms; used for the age
};

/** Health of one input of a RedundantSensor. */
struct SourceHealth {
    enum class State : uint8_t { OK, SUSPECT, EXCLUDED };
    State state;
    uint32_t bad;
    uint32_t good;
    ErrorCode last_error;
};

/** Fuses N ScalarSources of one quantity and excludes the ones that keep failing.
 *  The sources must outlive it. */
template <size_t N>
class RedundantSensor : public detail::Combined<N> {
public:
    explicit RedundantSensor(ScalarSource* const (&sources)[N],
                             const RedundantOptions& options = RedundantOptions())
        : detail::Combined<N>(sources), opt_(options) {
        quantity_ = sources[0]->quantity_at(0).quantity;
        size_t equivalent = 0;
        for (auto* s : sources) {
            QuantityChannel qc = s->quantity_at(0);
            detail::require(qc.quantity == quantity_, "all sources must deliver the same quantity");
            if (strcmp(qc.channel, "equivalent") == 0) equivalent++;
        }
        detail::require(quantity_ != Quantity::CO2 || equivalent == 0 || equivalent == N,
                        "equivalent CO2 cannot be mixed with other CO2 channels");
        if (opt_.strategy == Strategy::WEIGHTED) {
            detail::require(opt_.weights != nullptr, "weighted needs one positive weight per source");
            for (size_t i = 0; i < N; i++) {
                detail::require(opt_.weights[i] > 0, "weighted needs one positive weight per source");
                weights_[i] = opt_.weights[i];
            }
        }
        opt_.weights = nullptr;
        detail::require(!(opt_.max_deviation < 0), "max_deviation must be >= 0");
        detail::require(opt_.fail_after >= 1 && opt_.recover_after >= 1,
                        "fail_after and recover_after must be >= 1");
        detail::require(!(opt_.stale_after < 0), "stale_after must be >= 0");
    }

    QuantityChannel quantity_at(size_t) const override { return {quantity_, ""}; }

    Reading read() override {
        Reading readings[N];
        for (size_t i = 0; i < N; i++) readings[i] = this->sources_[i]->read();
        uint32_t now = opt_.clock();
        const bool check = opt_.max_deviation == opt_.max_deviation;

        bool cand[N], used[N], outlier[N];
        real values[N];
        size_t active = 0;
        for (size_t i = 0; i < N; i++) {
            cand[i] = is_candidate(readings[i], now);
            used[i] = cand[i] && !s_[i].excluded;
            outlier[i] = false;
            if (used[i]) values[active++] = readings[i].scalar();
        }
        if (check && active >= 3) {
            real m = median(values, active);
            for (size_t i = 0; i < N; i++) {
                if (used[i] && distance(readings[i].scalar(), m) > opt_.max_deviation) {
                    outlier[i] = true;
                    used[i] = false;
                }
            }
        }
        size_t n_used = 0;
        for (size_t i = 0; i < N; i++) n_used += used[i];
        const bool fused = n_used > 0;
        real value = fused ? fuse(readings, used) : (real)NAN;

        bool has_reference = fused;
        real reference = value;
        bool trusted_only = false;
        if (check && all_excluded()) {
            has_reference = recovery_reference(readings, cand, reference);
            for (size_t i = 0; i < N; i++) trusted_only |= cand[i] && !s_[i].disagreed;
        }

        for (size_t i = 0; i < N; i++) {
            State& s = s_[i];
            if (readings[i].error != ErrorCode::NONE) s.last_error = readings[i].error;
            bool good;
            if (!s.excluded)
                good = used[i];
            else
                good = cand[i] &&
                       (!check || (has_reference &&
                                   distance(readings[i].scalar(), reference) <= opt_.max_deviation &&
                                   !(trusted_only && s.disagreed)));
            if (good) {
                s.disagreed = false;
                s.bad = 0;
                s.good++;
                if (s.excluded && s.good >= opt_.recover_after) s.excluded = false;
            } else {
                if (cand[i] && (outlier[i] || (s.excluded && fused))) s.disagreed = true;
                s.good = 0;
                s.bad++;
                if (s.bad >= opt_.fail_after) s.excluded = true;
            }
        }

        if (!fused) return Reading::failure(quantity_, now, "", ErrorCode::NOT_READY);
        Quality quality = Quality::OK;
        uint32_t t = 0;
        bool first = true;
        real pair[2] = {0, 0};
        size_t k = 0;
        for (size_t i = 0; i < N; i++) {
            if (!used[i]) continue;
            t = first ? readings[i].t_ms : detail::older(t, readings[i].t_ms);
            first = false;
            if (k < 2) pair[k] = readings[i].scalar();
            k++;
        }
        if (check && n_used == 2 && distance(pair[0], pair[1]) > opt_.max_deviation)
            quality = Quality::SUSPECT;
        return Reading::of(value, quantity_, t, "", quality);
    }

    /** Health of source i, in the order given to the constructor. */
    SourceHealth health(size_t i) const {
        detail::require(i < N, "no such source");
        const State& s = s_[i];
        SourceHealth::State state = s.excluded ? SourceHealth::State::EXCLUDED
                                    : s.bad    ? SourceHealth::State::SUSPECT
                                               : SourceHealth::State::OK;
        return SourceHealth{state, s.bad, s.good, s.last_error};
    }

private:
    struct State {
        uint32_t bad = 0;
        uint32_t good = 0;
        ErrorCode last_error = ErrorCode::NONE;
        bool excluded = false;
        bool disagreed = false;
    };

    static real distance(real a, real b) { return a < b ? b - a : a - b; }

    static real median(real* values, size_t n) {
        detail::sort(values, n);
        return detail::median_of_sorted(values, n);
    }

    bool is_candidate(const Reading& r, uint32_t now) const {
        if (r.quality != Quality::OK && r.quality != Quality::SUSPECT) return false;
        real v = r.scalar();
        if (!(v - v == 0)) return false;  // NaN or infinite
        return opt_.stale_after != opt_.stale_after ||
               ticks_diff(now, r.t_ms) <= opt_.stale_after * 1000;
    }

    real fuse(const Reading* readings, const bool* used) const {
        real values[N];
        size_t n = 0;
        real sum = 0, weight = 0;
        for (size_t i = 0; i < N; i++) {
            if (!used[i]) continue;
            values[n++] = readings[i].scalar();
            real w = opt_.strategy == Strategy::WEIGHTED ? weights_[i] : 1;
            sum += w * readings[i].scalar();
            weight += w;
        }
        return opt_.strategy == Strategy::MEDIAN ? median(values, n) : sum / weight;
    }

    bool all_excluded() const {
        for (size_t i = 0; i < N; i++)
            if (!s_[i].excluded) return false;
        return true;
    }

    /** Value to judge excluded sources by while all sources are excluded; false if none. */
    bool recovery_reference(const Reading* readings, const bool* cand, real& out) const {
        real values[N];
        size_t n = 0;
        for (size_t i = 0; i < N; i++)
            if (cand[i] && !s_[i].disagreed) values[n++] = readings[i].scalar();
        if (n) {
            out = median(values, n);
            return true;
        }
        for (size_t i = 0; i < N; i++)
            if (cand[i]) values[n++] = readings[i].scalar();
        if (!n) return false;
        real m = median(values, n);
        size_t agreeing = 0;
        for (size_t i = 0; i < n; i++) agreeing += distance(values[i], m) <= opt_.max_deviation;
        if (2 * agreeing <= N) return false;
        out = m;
        return true;
    }

    RedundantOptions opt_;
    Quantity quantity_;
    real weights_[N] = {};
    State s_[N];
};

/** A ScalarSource computed as fn(values) from N other ScalarSources, which must outlive it. */
template <size_t N>
class DerivedSensor : public detail::Combined<N> {
public:
    /** Called with one value per input, in order. */
    typedef real (*Function)(const real (&values)[N]);

    DerivedSensor(Function fn, ScalarSource* const (&inputs)[N], Quantity quantity,
                  const char* channel = "")
        : detail::Combined<N>(inputs), fn_(fn), quantity_(quantity), channel_(channel) {
        detail::require(fn != nullptr, "fn must not be null");
    }

    QuantityChannel quantity_at(size_t) const override { return {quantity_, channel_}; }

    Reading read() override {
        real values[N];
        uint32_t t = 0;
        Quality quality = Quality::OK;
        ErrorCode error = ErrorCode::NONE;
        bool failed = false;
        for (size_t i = 0; i < N; i++) {
            Reading r = this->sources_[i]->read();
            t = i ? detail::older(t, r.t_ms) : r.t_ms;
            quality = worst(quality, r.quality);
            if (r.quality == Quality::ERROR && !failed) {
                failed = true;
                error = r.error;
            }
            values[i] = r.scalar();
        }
        if (failed) return Reading::failure(quantity_, t, channel_, error);
        real value = (real)NAN;
#if defined(__cpp_exceptions)
        try {
            value = fn_(values);
        } catch (...) {
            value = (real)NAN;
        }
#else
        value = fn_(values);
#endif
        if (value != value) return Reading::failure(quantity_, t, channel_, ErrorCode::RANGE);
        return Reading::of(value, quantity_, t, channel_, quality);
    }

private:
    Function fn_;
    Quantity quantity_;
    const char* channel_;
};

/** Polls up to Capacity sources, each at its own drift-free period, without threads. */
template <size_t Capacity = 8>
class Scheduler {
public:
    typedef void (*Callback)(const Reading& reading, void* ctx);

    explicit Scheduler(Clock clock = Clock::system(), Sleep sleep = Sleep::system())
        : clock_(clock), sleep_(sleep) {}

    /** Call callback(reading, ctx) for every reading of source, once per period.
     *  The source must outlive the scheduler. */
    void add(Source& source, double period_s, Callback callback, void* ctx = nullptr) {
        int32_t p = detail::period_ms(period_s, source);
        detail::require(size_ < Capacity, "scheduler is full");
        detail::require(callback != nullptr, "callback must not be null");
        entries_[size_++] = Entry{&source, callback, ctx, p, 0, false};
    }

    /** Acquire every source that is due; return the seconds until the next one is. */
    double run_once() {
        detail::require(size_ > 0, "no sources added");
        for (size_t i = 0; i < size_; i++) {
            Entry& e = entries_[i];
            uint32_t now = clock_();
            if (!e.started) {
                e.due = now;
                e.started = true;
            }
            int32_t late = ticks_diff(now, e.due);
            if (late < 0) continue;
            uint32_t slot = ticks_add(e.due, (late / e.period) * e.period);
            e.due = ticks_add(slot, e.period);
            Reading buffer[MAX_READINGS];
            size_t n = e.source->read_all(buffer, MAX_READINGS);
            for (size_t k = 0; k < n; k++) e.callback(buffer[k], e.ctx);
        }
        uint32_t now = clock_();
        int32_t wait = ticks_diff(entries_[0].due, now);
        for (size_t i = 1; i < size_; i++) {
            int32_t w = ticks_diff(entries_[i].due, now);
            if (w < wait) wait = w;
        }
        return wait > 0 ? wait / 1000.0 : 0;
    }

    /** Run forever, sleeping between acquisitions. */
    void run() {
        for (;;) {
            uint32_t ms = (uint32_t)(run_once() * 1000 + 0.5);
            if (ms) sleep_(ms);
        }
    }

private:
    struct Entry {
        Source* source;
        Callback callback;
        void* ctx;
        int32_t period;
        uint32_t due;
        bool started;
    };

    Clock clock_;
    Sleep sleep_;
    Entry entries_[Capacity] = {};
    size_t size_ = 0;
};

}  // namespace periph_sensors
