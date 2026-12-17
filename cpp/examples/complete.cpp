// Tour of an adapter source: channels, readings, filters, errors. Needs no hardware, only
// periph's headers. StandInDriver answers like periph's INA219 driver. With a chip attached,
// include <chips/power/INA219.h> and write: adapters::power::Ina219Source src(i2c, 0.1f);
//
//   g++ -std=c++14 -Icpp/src -I$PERIPH_DIR/cpp/src cpp/examples/complete.cpp -o complete
#include <connection/RegisterConnection.h>
#include <periph_sensors.h>
#include <periph_sensors/adapters/power.h>
#include <stdio.h>

using namespace periph_sensors;
namespace power = periph_sensors::adapters::power;

struct StandInDriver {
    bool unplugged = false;
    float voltage() { return unplugged ? NAN : 12.04f; }
    float shunt_voltage() { return 0.0512f; }
    float current() { return 0.512f; }
    float power() { return 6.16f; }
};

typedef adapters::detail::ChipSource<power::Ina219Chip<StandInDriver>> StandInSource;

int main() {
    StandInDriver driver;
    StandInSource src(driver);  // Wrap a driver, (driver) or (driver, probe)
    // With (connection, driver args...) the source constructs INA219Minimal itself.

    size_t count = src.quantity_count();  // Count what a measurement delivers, () → size_t
    // The order is fixed and is also the order of the readings.
    for (size_t i = 0; i < count; i++) {
        QuantityChannel qc = src.quantity_at(i);  // Describe one output, (i) → {quantity, channel}
        printf("output %zu: quantity %d channel '%s'\n", i, (int)qc.quantity, qc.channel);
    }

    printf("min interval %g s\n", src.min_interval());  // Shortest measurement interval, () → s
    // 0 means unrestricted: every read measures.

    printf("ready %d\n", (int)src.is_ready());  // Check whether a read would wait, () → bool
    // The periph adapters measure inside read, so this is always true.

    src.trigger();  // Start a measurement, ()
    // A no-op for these sources; present so that all sources share one interface.

    Reading readings[MAX_READINGS];
    size_t n = src.read(readings, MAX_READINGS);  // Measure all channels, (out, capacity) → count
    // All readings of one measurement share t_ms and are in SI units.
    for (size_t i = 0; i < n; i++)
        printf("'%s' %g at %u ms\n", readings[i].channel, (double)readings[i].scalar(),
               (unsigned)readings[i].t_ms);

    ScalarChannel shunt = src.channel(Quantity::VOLTAGE, "shunt");  // Select one value, (quantity, channel) → ScalarSource
    // Raises if the source does not provide the pair.
    printf("shunt voltage %g V\n", (double)shunt.read().scalar());

    ScalarChannel amps = src.channel(Quantity::CURRENT);  // Select the current, (quantity) → ScalarSource
    Ema ema(0.2);
    Filtered smooth = ema.filter(amps);  // Smooth one channel, (source) → ScalarSource
    // A filtered channel is itself a ScalarSource; filter and channel must outlive it.
    Poller poller(smooth, 0.1);  // Poll periodically, (source, period_s s)
    // Slot 0 is acquired at once, later slots every period_s without drift.
    for (int i = 0; i < 3; i++) {
        Reading r = poller.next();  // Wait for the next slot and read, () → Reading
        printf("current %.3f A\n", (double)r.scalar());
    }

    driver.unplugged = true;
    Reading bad = src.channel(Quantity::VOLTAGE).read();  // Read an invalid value, () → Reading
    // A failed value does not throw: the reading has quality ERROR and an error code.
    printf("failed: %s\n", name(bad.error));

    src.close();  // Release the source, ()
    // The periph connection stays open; it belongs to the caller.
}
