/** @file
 *  Shared implementation of the chip sources. See specs/adapters.md.
 *
 *  A chip source is ChipSource<Chip>, where Chip is a traits type naming the periph driver
 *  class, its outputs and how to measure once. Nothing here includes periph: the driver and
 *  connection classes are only forward-declared, and templates are instantiated when a
 *  source is used. Include the periph header of the chip you use yourself.
 */
#pragma once
#include <new>
#include <utility>

#include "../source.h"

// periph's connection base classes (global namespace).
class Connection;
class RegisterConnection;

namespace periph_sensors {
namespace adapters {

namespace detail {

template <class B>
class ProbeBase : public B {
public:
    explicit ProbeBase(B& inner) : B(inner.intPin(), inner.enPin()), inner_(inner) {}

    /** Forget earlier failures. */
    void clear() { failed_ = false; }
    /** True if any transfer failed since the last clear(). */
    bool failed() const { return failed_; }
    const bool* failed_flag() const { return &failed_; }
    /** Byte that reads return once a transfer has failed, until the next clear();
     *  0 leaves the connection's zero fill. */
    void fill_after_failure(uint8_t byte) { fill_ = byte; }

    void enable() override { inner_.enable(); }
    void disable() override { inner_.disable(); }
    size_t available() const override { return inner_.available(); }

protected:
    void _write(const uint8_t* data, size_t len) override {
        inner_.write(data, len);
        note();
    }
    void _read(uint8_t* buf, size_t len) override {
        inner_.read(buf, len);
        note();
        fill(buf, len);
    }
    void _write_read(const uint8_t* data, size_t data_len, uint8_t* buf, size_t buf_len) override {
        inner_.write_read(data, data_len, buf, buf_len);
        note();
        fill(buf, buf_len);
    }
    void fill(uint8_t* buf, size_t len) {
        if (failed_ && fill_) memset(buf, fill_, len);
    }
    void note() {
        bool ok = inner_.ok();
        failed_ = failed_ || !ok;
        this->_setOk(ok);
    }

    B& inner_;
    bool failed_ = false;
    uint8_t fill_ = 0;
};

template <class B>
class ProbeImpl : public ProbeBase<B> {
public:
    using ProbeBase<B>::ProbeBase;
};

// Register access is virtual and SPI overrides it, so it is forwarded as such.
template <class B>
class RegisterProbeImpl : public ProbeBase<B> {
public:
    using ProbeBase<B>::ProbeBase;
    using B::read;
    using B::write;

    void read(uint32_t reg, uint8_t* buf, size_t len) override {
        this->inner_.read(reg, buf, len);
        this->note();
        this->fill(buf, len);
    }
    void write(uint32_t reg, const uint8_t* data, size_t len) override {
        this->inner_.write(reg, data, len);
        this->note();
    }
};

template <class C>
struct ProbeFor {
    typedef ProbeImpl<C> type;
};
template <>
struct ProbeFor<::RegisterConnection> {
    typedef RegisterProbeImpl<::RegisterConnection> type;
};

/** Stands in for a probe where the connection is not a periph byte connection (DHT11). */
template <class C>
class NoProbe {
public:
    explicit NoProbe(C& inner) : inner_(inner) {}
    operator C&() { return inner_; }
    void clear() {}
    bool failed() const { return false; }
    void fill_after_failure(uint8_t) {}

private:
    C& inner_;
};

template <class C, bool Probed>
struct ProbeSelect {
    typedef typename ProbeFor<C>::type type;
};
template <class C>
struct ProbeSelect<C, false> {
    typedef NoProbe<C> type;
};

}  // namespace detail

/**
 * A periph connection wrapper that remembers failed transfers.
 *
 * Many periph drivers return a bare float and report a NACK only through Connection::ok().
 * A source that constructs its own driver puts a probe in between by itself. To get the same
 * with a driver you construct, construct it on a probe and pass both to the source:
 *
 *     adapters::Probe<RegisterConnection> probe(i2c);
 *     INA219Full driver(probe);
 *     adapters::power::Ina219Source power(driver, probe);
 *
 * @tparam C `Connection` or `RegisterConnection`, whichever the driver's constructor takes.
 */
template <class C>
using Probe = typename detail::ProbeFor<C>::type;

namespace detail {

/** How one output of a measurement becomes a Reading: value * scale + offset. */
struct Output {
    Quantity quantity;
    const char* channel;
    real scale;
    real offset;
};

// Conversions to SI, as (scale, offset) arguments of Output.
#define PERIPH_SENSORS_SI (real)1, (real)0
#define PERIPH_SENSORS_C (real)1, (real)273.15
#define PERIPH_SENSORS_PCT (real)0.01, (real)0
#define PERIPH_SENSORS_HPA (real)100, (real)0
#define PERIPH_SENSORS_G (real)9.80665, (real)0
#define PERIPH_SENSORS_DPS (real)0.017453292519943295, (real)0
#define PERIPH_SENSORS_UT (real)1e-6, (real)0
#define PERIPH_SENSORS_MM (real)0.001, (real)0
#define PERIPH_SENSORS_WH (real)3600, (real)0
#define PERIPH_SENSORS_PPM (real)1e-6, (real)0
#define PERIPH_SENSORS_PPB (real)1e-9, (real)0
#define PERIPH_SENSORS_UGM3 (real)1e-9, (real)0
#define PERIPH_SENSORS_MGM3 (real)1e-6, (real)0

/** What a Chip::measure() may need besides the driver. */
template <class State, class ProbeT>
struct Context {
    State& state;
    uint32_t t_ms;
    const ProbeT* probe;  ///< null when a driver was passed without a probe
    const bool* extra_failed;
    bool suspect;  ///< set by measure() to mark all OK readings SUSPECT

    bool bus_failed() const {
        return (probe && probe->failed()) || (extra_failed && *extra_failed);
    }
};

struct NoState {};

/** Parameter type of a driver method `bool read(T&)`. */
template <class F>
struct ArgOf;
template <class R, class C, class A>
struct ArgOf<R (C::*)(A&)> {
    typedef A type;
};

/** Defaults of a chip traits type. */
template <class D, class C>
struct ChipBase {
    typedef D Driver;
    typedef C Conn;
    typedef NoState State;
    /** min_interval() in seconds. */
    static constexpr double interval = 0;
    /** True if the connection can be wrapped in a probe. */
    static constexpr bool probed = true;
    /** True if measure() detects bus failures itself (the driver reports them). Otherwise any
     *  failed transfer during measure() makes the measurement ERROR / BUS. */
    static constexpr bool self_checked = false;
    /** True if init() detects bus failures itself. */
    static constexpr bool init_checked = false;
    /** See ProbeBase::fill_after_failure(); applied while measure() runs. For drivers that
     *  poll a ready bit without a timeout. */
    static constexpr uint8_t failure_fill = 0;
    static bool init(D&) { return true; }
    static void start(State&, uint32_t) {}
    template <class S>
    static void finish(S&, Reading*) {}
};

/** Error code for a periph driver that uses negative ERR_* values. */
inline ErrorCode from_last_error(int error, int timeout) {
    return error == timeout ? ErrorCode::TIMEOUT : ErrorCode::BUS;
}

template <class Chip>
class ChipSource : public CachedSensor<Chip::N> {
    typedef typename Chip::Driver D;
    typedef typename Chip::Conn C;

public:
    typedef typename ProbeSelect<C, Chip::probed>::type ProbeT;

    /** Construct the periph driver on connection; further arguments go to its constructor.
     *  Drivers that configure the chip in their constructor give ERROR / BUS on every read
     *  if the chip did not answer then; see construction_ok(). */
    template <class... Args>
    explicit ChipSource(C& connection, Args&&... args)
        : probe_(new (probe_storage_) ProbeT(connection)), owned_(true) {
        probe_->clear();
        driver_ = new (driver_storage_) D(*probe_, std::forward<Args>(args)...);
        // Drivers that report failures from read() recover on their own.
        construction_ok_ = Chip::self_checked || !probe_->failed();
        Chip::start(state_, this->clock_());
    }

    /** Wrap a driver the caller constructed and initialised. Bus failures of drivers that do
     *  not report them go unnoticed; use the two-argument form to detect them. */
    explicit ChipSource(D& driver) : driver_(&driver), inited_(true) {
        Chip::start(state_, this->clock_());
    }

    /** Wrap a driver that the caller constructed on probe and initialised. */
    ChipSource(D& driver, ProbeT& probe) : probe_(&probe), driver_(&driver), inited_(true) {
        Chip::start(state_, this->clock_());
    }

    ChipSource(const ChipSource&) = delete;
    ChipSource& operator=(const ChipSource&) = delete;

    ~ChipSource() {
        if (!owned_) return;
        driver_->~D();
        probe_->~ProbeT();
    }

    /** The periph driver, for configuration beyond what the source exposes. */
    D& driver() { return *driver_; }

    /** False if the chip did not answer while the driver was being constructed. */
    bool construction_ok() const { return construction_ok_; }

    typename Chip::State& state() { return state_; }

    void set_clock(Clock clock) override {
        this->clock_ = clock;
        Chip::start(state_, clock());
    }

    size_t quantity_count() const override { return Chip::N; }
    QuantityChannel quantity_at(size_t i) const override {
        const Output& o = Chip::outputs()[i];
        return {o.quantity, o.channel};
    }
    double min_interval() const override { return Chip::interval; }

protected:
    /** A second failure flag to watch, for chips with two connections. */
    void watch(const bool* failed) { extra_failed_ = failed; }

    void measure(uint32_t t_ms, Reading* out) override {
        float raw[Chip::VALUES];
        Context<typename Chip::State, ProbeT> ctx{state_, t_ms, probe_, extra_failed_, false};
        ErrorCode error;
#if defined(__cpp_exceptions)
        try {
            error = acquire(raw, ctx);
        } catch (...) {
            error = ErrorCode::BUS;
        }
#else
        error = acquire(raw, ctx);
#endif
        size_t v = 0;
        for (size_t i = 0; i < Chip::N; i++) {
            const Output& o = Chip::outputs()[i];
            if (error != ErrorCode::NONE) {
                out[i] = Reading::failure(o.quantity, t_ms, o.channel, error);
                continue;
            }
            size_t width = is_vector(o.quantity) ? 3 : 1;
            bool finite = true;
            Reading r = Reading::of(0, o.quantity, t_ms, o.channel,
                                    ctx.suspect ? Quality::SUSPECT : Quality::OK);
            for (size_t k = 0; k < width; k++) {
                float x = raw[v++];
                finite = finite && x - x == 0;
                r.value[k] = (real)x * o.scale + o.offset;
            }
            out[i] = finite ? r : Reading::failure(o.quantity, t_ms, o.channel, ErrorCode::RANGE);
        }
        if (error == ErrorCode::NONE) Chip::finish(state_, out);
    }

private:
    void clear() {
        if (probe_) probe_->clear();
        if (extra_failed_) *const_cast<bool*>(extra_failed_) = false;
    }

    template <class Ctx>
    ErrorCode acquire(float* raw, Ctx& ctx) {
        if (!construction_ok_) return ErrorCode::BUS;
        if (!inited_) {
            clear();
            if (!Chip::init(*driver_)) return ErrorCode::BUS;
            if (!Chip::init_checked && ctx.bus_failed()) return ErrorCode::BUS;
            inited_ = true;
        }
        clear();
        if (probe_) probe_->fill_after_failure(Chip::failure_fill);
        ErrorCode error = Chip::measure(*driver_, raw, ctx);
        if (probe_) probe_->fill_after_failure(0);
        if (!Chip::self_checked && ctx.bus_failed()) return ErrorCode::BUS;
        return error;
    }

    alignas(ProbeT) unsigned char probe_storage_[sizeof(ProbeT)];
    alignas(D) unsigned char driver_storage_[sizeof(D)];
    ProbeT* probe_ = nullptr;
    D* driver_ = nullptr;
    const bool* extra_failed_ = nullptr;
    typename Chip::State state_{};
    bool owned_ = false;
    bool inited_ = false;
    bool construction_ok_ = true;
};

}  // namespace detail
}  // namespace adapters
}  // namespace periph_sensors
