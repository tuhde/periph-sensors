// Smooth a temperature reading once per period. Needs no hardware and no periph:
// MockSource stands in for a real sensor. complete.cpp and demo.cpp show the periph adapters.
//
//   g++ -std=c++14 -Icpp/src cpp/examples/minimal.cpp -o minimal
#include <periph_sensors.h>
#include <stdio.h>

using namespace periph_sensors;

int main() {
    const MockValue values[] = {kelvin(21.0), kelvin(21.4), kelvin(20.8), kelvin(25.0), kelvin(21.1)};
    MockSource src(Quantity::TEMPERATURE, values);   // Create mock source, (quantity, values, channel="")
    Ema ema(0.2);                                    // Create the filter, (alpha)
    Filtered temp = ema.filter(src);                 // Wrap the source, (source) → ScalarSource
    Poller poller(temp, 0.2);                        // Poll periodically, (source, period_s s)

    for (int i = 0; i < 5; i++) {
        Reading r = poller.next();                   // Wait for the next slot and read, () → Reading
        printf("%.2f °C\n", (double)celsius(r.scalar()));  // Convert for display, (k K) → °C
    }
}
