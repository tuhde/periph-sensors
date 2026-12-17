/** @file
 *  Sources for the periph imu chips. See specs/adapters.md.
 *
 *  Including this file loads no periph drivers: include the periph header of each chip you use.
 */
#pragma once
#include "detail.h"

class ICM20948Minimal;
class LSM6DSLMinimal;
class MPU6050Minimal;
class MPU9250Minimal;
class MPU9255Minimal;
class QMI8658AMinimal;
class ICM20948Full;
class MPU9250Full;
class MPU9255Full;
class BNO055Full;

namespace periph_sensors {
namespace adapters {
namespace imu {

namespace ps_detail = ::periph_sensors::adapters::detail;

// The magnetometers of ICM20948, MPU9250 and MPU9255 need the Full driver with enable_mag()
// called: construct and set up that driver yourself and pass it to the ...MagSource.
template <class D>
struct Icm20948Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Icm20948Source = ps_detail::ChipSource<Icm20948Chip<::ICM20948Minimal>>;

template <class D>
struct Lsm6dslChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Lsm6dslSource = ps_detail::ChipSource<Lsm6dslChip<::LSM6DSLMinimal>>;

template <class D>
struct Mpu6050Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Mpu6050Source = ps_detail::ChipSource<Mpu6050Chip<::MPU6050Minimal>>;

template <class D>
struct Mpu9250Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Mpu9250Source = ps_detail::ChipSource<Mpu9250Chip<::MPU9250Minimal>>;

template <class D>
struct Mpu9255Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Mpu9255Source = ps_detail::ChipSource<Mpu9255Chip<::MPU9255Minimal>>;

template <class D>
struct Qmi8658aChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Qmi8658aSource = ps_detail::ChipSource<Qmi8658aChip<::QMI8658AMinimal>>;

template <class D>
struct Icm20948MagChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 9;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI},
                                              {Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        if (!d.mag(v[6], v[7], v[8])) v[6] = v[7] = v[8] = NAN;
        return ErrorCode::NONE;
    }
};
using Icm20948MagSource = ps_detail::ChipSource<Icm20948MagChip<::ICM20948Full>>;

template <class D>
struct Mpu9250MagChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 9;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI},
                                              {Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        d.mag(v[6], v[7], v[8]);
        return ErrorCode::NONE;
    }
};
using Mpu9250MagSource = ps_detail::ChipSource<Mpu9250MagChip<::MPU9250Full>>;

template <class D>
struct Mpu9255MagChip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 3;
    static constexpr size_t VALUES = 9;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::ANGULAR_RATE, "", PERIPH_SENSORS_SI},
                                              {Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.accel(v[0], v[1], v[2]);
        d.gyro(v[3], v[4], v[5]);
        d.mag(v[6], v[7], v[8]);
        return ErrorCode::NONE;
    }
};
using Mpu9255MagSource = ps_detail::ChipSource<Mpu9255MagChip<::MPU9255Full>>;

template <class D>
struct Bno055Chip : ps_detail::ChipBase<D, ::RegisterConnection> {
    static constexpr size_t N = 2;
    static constexpr size_t VALUES = 6;
    static const ps_detail::Output* outputs() {
        static const ps_detail::Output o[] = {{Quantity::ACCELERATION, "", PERIPH_SENSORS_SI},
                                              {Quantity::MAGNETIC_FLUX, "", PERIPH_SENSORS_UT}};
        return o;
    }
    template <class Ctx>
    static ErrorCode measure(D& d, float* v, Ctx& ctx) {
        (void)ctx;
        d.acceleration(v[0], v[1], v[2]);
        d.magnetic_field(v[3], v[4], v[5]);
        return ErrorCode::NONE;
    }
};
using Bno055Source = ps_detail::ChipSource<Bno055Chip<::BNO055Full>>;

}  // namespace imu
}  // namespace adapters
}  // namespace periph_sensors
