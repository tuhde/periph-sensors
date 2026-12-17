// Smooth a temperature reading once per period. Needs no hardware.
//
// MockSource stands in for a real sensor; complete and demo show the periph adapters.
package main

import (
	"fmt"
	"log"

	sensors "github.com/tuhde/periph-sensors/go"
)

func main() {
	src, err := sensors.NewMockSource(sensors.Temperature, "", 294.15, 294.55, 293.95, 298.15, 294.25) // Create mock source, (quantity, channel, values...) → *MockSource, error
	if err != nil {
		log.Fatal(err)
	}
	ema, err := sensors.NewEma(0.2) // Create an EMA, (alpha) → *Ema, error
	if err != nil {
		log.Fatal(err)
	}
	poller, err := sensors.NewPoller(ema.Filter(src), 0.2, nil, nil) // Poll periodically, (source, period s, clock ms, sleep ms) → *Poller, error
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		r := poller.Next()                                // Wait for the next slot and read, () → Reading
		fmt.Printf("%.2f °C\n", sensors.Celsius(r.Value)) // Convert for display, (k K) → Float °C
	}
}
