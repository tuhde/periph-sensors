// Three redundant temperature sensors, one of which fails. Needs no hardware, only periph's
// headers. StandInDriver answers like the BME280, SHT31 and AHT20 drivers, so the chip of the
// third sensor can be swapped by changing the one line marked below. With chips attached,
// construct each source on its periph connection instead of passing a driver.
//
//   g++ -std=c++14 -Icpp/src -I$PERIPH_DIR/cpp/src cpp/examples/demo.cpp -o demo
#include <connection/RegisterConnection.h>
#include <periph_sensors_full.h>
#include <periph_sensors/adapters/environmental.h>
#include <periph_sensors/adapters/humidity.h>
#include <stdio.h>

using namespace periph_sensors;
namespace environmental = periph_sensors::adapters::environmental;
namespace humidity = periph_sensors::adapters::humidity;
using periph_sensors::adapters::detail::ChipSource;

template <class D>
using Third = environmental::Aht20Chip<D>;  // or environmental::Bme280Chip<D>, or humidity::Sht31Chip<D>

struct StandInDriver {
    float t;
    int left;  // measurements until it stops answering; negative = never

    float temperature() {  // BME280
        if (left == 0) return NAN;
        if (left > 0) left--;
        return t;
    }
    float humidity() { return 45.0f; }    // BME280
    float pressure() { return 1013.25f; } // BME280, hPa
    bool read(float& temperature_c, float& humidity_pct) {  // SHT31, AHT20
        temperature_c = temperature();
        humidity_pct = 45.0f;
        return temperature_c == temperature_c;
    }
};

// The clock advances only when the poller sleeps, so that the AHT20's 1 s minimum
// interval passes without the demo having to wait for it.
static uint32_t now = 0;
static const Clock demo_clock = {[](void*) { return now; }, nullptr};
static const Sleep demo_sleep = {[](void*, uint32_t ms) { now += ms; }, nullptr};

int main() {
    // --- Three sources, one quantity ------------------------------------------------------
    // Different chips with different driver APIs and units all deliver TEMPERATURE in kelvin,
    // so they can be fused directly. The third one stops answering after four measurements.
    StandInDriver d1{21.3f, -1}, d2{21.6f, -1}, d3{21.4f, 4};
    ChipSource<environmental::Bme280Chip<StandInDriver>> s1(d1);  // Wrap a BME280 driver, (driver)
    ChipSource<humidity::Sht31Chip<StandInDriver>> s2(d2);        // Wrap an SHT31 driver, (driver)
    ChipSource<Third<StandInDriver>> s3(d3);                      // Wrap the third driver, (driver)
    s1.set_clock(demo_clock);
    s2.set_clock(demo_clock);
    s3.set_clock(demo_clock);

    ScalarChannel t1 = s1.channel(Quantity::TEMPERATURE);  // Select each temperature, (quantity) → ScalarSource
    ScalarChannel t2 = s2.channel(Quantity::TEMPERATURE);
    ScalarChannel t3 = s3.channel(Quantity::TEMPERATURE);
    ScalarSource* inputs[] = {&t1, &t2, &t3};

    RedundantOptions options;
    options.max_deviation = 1.0;
    options.fail_after = 3;
    options.clock = demo_clock;
    RedundantSensor<3> room(inputs, options);  // Fuse the channels, (sources, options) → ScalarSource

    // --- Watch the failure ----------------------------------------------------------------
    // The fused value stays available throughout. The third source turns SUSPECT on its first
    // failed read and EXCLUDED on the third in a row; health() says which one needs attention.
    static const char* const states[] = {"OK", "SUSPECT", "EXCLUDED"};
    Poller poller(room, 1, demo_clock, demo_sleep);  // Poll each second, (source, period_s s, clock, sleep)
    for (int cycle = 1; cycle <= 8; cycle++) {
        Reading r = poller.next();  // Fuse one measurement, () → Reading
        if (r.quality == Quality::ERROR)
            printf("%d %s", cycle, name(r.error));
        else
            printf("%d %.2f °C", cycle, (double)celsius(r.scalar()));  // Convert for display, (k K) → °C
        for (size_t i = 0; i < 3; i++)
            printf("  %s", states[(int)room.health(i).state]);  // Get per-source health, (i) → SourceHealth
        printf("\n");
    }
}
