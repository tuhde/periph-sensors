/** @file
 *  Full-stage source interfaces: Vector3Source and ImageSource. See specs/source_interface.md.
 */
#pragma once
#include "source.h"

namespace periph_sensors {

/** A source whose read() returns one Reading with a 3-vector value. */
class Vector3Source : public Source {
public:
    virtual Reading read() = 0;

    size_t quantity_count() const override { return 1; }
    size_t read_all(Reading* out, size_t capacity) override {
        if (capacity == 0) return 0;
        out[0] = read();
        return 1;
    }
};

/** A source whose read() returns one Reading whose image is a row-major array. */
class ImageSource : public Source {
public:
    virtual Reading read() = 0;
    virtual size_t width() const = 0;
    virtual size_t height() const = 0;

    size_t quantity_count() const override { return 1; }
    size_t read_all(Reading* out, size_t capacity) override {
        if (capacity == 0) return 0;
        out[0] = read();
        return 1;
    }
};

/** One vector channel of a Sensor. The sensor must outlive it. */
class VectorChannel : public Vector3Source {
public:
    VectorChannel(Sensor& sensor, size_t index) : sensor_(&sensor), index_(index) {}

    Reading read() override { return sensor_->read_at(index_); }
    QuantityChannel quantity_at(size_t) const override { return sensor_->quantity_at(index_); }
    void trigger() override { sensor_->trigger(); }
    bool is_ready() override { return sensor_->is_ready(); }
    double min_interval() const override { return sensor_->min_interval(); }
    void close() override { sensor_->close(); }

private:
    Sensor* sensor_;
    size_t index_;
};

/** A source for one vector (quantity, channel) of sensor. Raises if it is not provided. */
inline VectorChannel vector_channel(Sensor& sensor, Quantity quantity, const char* channel = "") {
    size_t i = sensor.find(quantity, channel);
    detail::require(i < sensor.quantity_count(), "sensor does not provide this channel");
    detail::require(is_vector(quantity), "scalar quantity: use channel()");
    return VectorChannel(sensor, i);
}

}  // namespace periph_sensors
