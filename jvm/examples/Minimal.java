// Smooth a temperature reading once per period. Needs no hardware.
// MockSource stands in for a real sensor; Complete.java and Demo.java show the periph adapters.

import it.uhde.periph.sensors.Ema;
import it.uhde.periph.sensors.MockSource;
import it.uhde.periph.sensors.Poller;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import it.uhde.periph.sensors.Units;
import java.util.List;

public class Minimal {
    public static void main(String[] args) {
        var values = List.of(294.15, 294.55, 293.95, 298.15, 294.25);
        var src = new MockSource(Quantity.TEMPERATURE, values);    // Create mock source, (quantity, values) → ScalarSource
        ScalarSource temp = new Ema(0.2).filter(src);              // Wrap source in an EMA, (source) → ScalarSource
        var poller = new Poller(temp, 0.2);                        // Poll periodically, (source, periodS s)

        for (int i = 0; i < values.size(); i++) {
            Reading r = poller.next();                             // Wait for the next slot and read, () → Reading
            System.out.printf("%.2f °C%n", Units.celsius(r.value())); // Convert for display, (k K) → double °C
        }
    }
}
