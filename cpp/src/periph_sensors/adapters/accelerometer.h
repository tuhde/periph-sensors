/** @file
 *  Sources for the periph accelerometer chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class ADXL345Minimal;
class ADXL362Minimal;
class BMA150Minimal;
class BMA180Minimal;
class LIS3DHMinimal;
class MMA8451QMinimal;
class FXOS8700Minimal;
class LSM303Minimal;

namespace periph_sensors {
namespace adapters {
namespace accelerometer {

namespace ps_detail = ::periph_sensors::adapters::detail;

template <class D>
struct Adxl345Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Adxl345Source = ps_detail::ChipSource<Adxl345Chip<::ADXL345Minimal>>;

template <class D>
struct Adxl362Chip : ps_detail::ChipBase<D, ::Connection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static bool init(D& d) {
        d.init();
        return true;
    }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Adxl362Source = ps_detail::ChipSource<Adxl362Chip<::ADXL362Minimal>>;

template <class D>
struct Bma150Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Bma150Source = ps_detail::ChipSource<Bma150Chip<::BMA150Minimal>>;

template <class D>
struct Bma180Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Bma180Source = ps_detail::ChipSource<Bma180Chip<::BMA180Minimal>>;

template <class D>
struct Lis3dhChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Lis3dhSource = ps_detail::ChipSource<Lis3dhChip<::LIS3DHMinimal>>;

template <class D>
struct Mma8451qChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 1;
    static constexpr size_t VALUES = 3;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.read(v[0], v[1], v[2]);
        return ErrorCode::NONE;
    }
};
using Mma8451qSource = ps_detail::ChipSource<Mma8451qChip<::MMA8451QMinimal>>;

template <class D>
struct Fxos8700Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static constexpr bool init_checked = true;
    static bool init(D& d) { return d.init(); }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G},
                                              {Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.readAccel(v[0], v[1], v[2]);
        d.readMag(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Fxos8700Source = ps_detail::ChipSource<Fxos8700Chip<::FXOS8700Minimal>>;

template <class D>
struct Lsm303Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static bool init(D& d) {
        d.init();
        return true;
    }
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_G},
                                              {Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.readAcceleration(v[0], v[1], v[2]);
        d.readMagnetic(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};

namespace lsm303_detail {
/** Owns the probe on the magnetometer connection; a base, so it outlives the driver. */
template <class C>
class MagProbe {
protected:
    typedef typename ps_detail::ProbeFor<C>::type ProbeT;
    MagProbe() {}
    explicit MagProbe(C& connection) : mag_probe_(new (storage_) ProbeT(connection)) {}
    ~MagProbe() {
        if (mag_probe_) mag_probe_->~ProbeT();
    }
    alignas(ProbeT) unsigned char storage_[sizeof(ProbeT)];
    ProbeT* mag_probe_ = nullptr;
};
}  // namespace lsm303_detail

/** LSM303: acceleration and magnetic flux density. The two dies have a connection each. */
template <class D, class C = ::RegisterConnection>
class Lsm303SourceFor : private lsm303_detail::MagProbe<C>,
                        public ps_detail::ChipSource<Lsm303Chip<D>> {
    typedef lsm303_detail::MagProbe<C> Mag;
    typedef ps_detail::ChipSource<Lsm303Chip<D>> Base;

public:
    Lsm303SourceFor(C& accel, C& mag) : Mag(mag), Base(accel, static_cast<C&>(*this->mag_probe_)) {
        this->watch(this->mag_probe_->failed_flag());
    }
    /** Wrap a driver the caller constructed and initialised. */
    explicit Lsm303SourceFor(D& driver) : Base(driver) {}
};
using Lsm303Source = Lsm303SourceFor<::LSM303Minimal>;

}  // namespace accelerometer
}  // namespace adapters
}  // namespace periph_sensors
