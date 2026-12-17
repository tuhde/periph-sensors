// Three redundant temperature sensors, one of which fails. Needs no hardware.
//
// Three different chips run on periph's MockConnection, each with its own register contents.
// With chips attached, replace each MockConnection by an I2CConnection.

import it.uhde.periph.connection.MockConnection;
import it.uhde.periph.sensors.Poller;
import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.Units;
import it.uhde.periph.sensors.adapters.temperature.Lm75bSource;
import it.uhde.periph.sensors.adapters.temperature.Stds75Source;
import it.uhde.periph.sensors.adapters.temperature.Tmp102Source;
import it.uhde.periph.sensors.full.RedundantSensor;
import java.io.IOException;

public class Demo {
    private static MockConnection chip(int msb, int lsb) {
        var c = new MockConnection();
        c.setRegister(0x00, msb, lsb);
        return c;
    }

    public static void main(String[] args) throws IOException {
        // --- Three sources, one quantity ------------------------------------------------
        // Different chips with different drivers all deliver TEMPERATURE in kelvin, so they
        // can be fused directly.
        var third = chip(0x15, 0x80);
        var tmp102 = Tmp102Source.create(chip(0x15, 0x40));        // TMP102 at 21.25 °C, (connection) → Tmp102Source
        var lm75b = Lm75bSource.create(chip(0x15, 0x60));          // LM75B at 21.375 °C, (connection) → Lm75bSource
        var stds75 = Stds75Source.create(third);                   // STDS75 at 21.5 °C, (connection) → Stds75Source

        var room = RedundantSensor.of(                             // Fuse the channels, (sources...) → Builder
                        tmp102.channel(Quantity.TEMPERATURE),      // Select each temperature, (quantity) → ScalarSource
                        lm75b.channel(Quantity.TEMPERATURE),
                        stds75.channel(Quantity.TEMPERATURE))
                .maxDeviation(1.0)                                 // Outlier threshold, (deviation K) → Builder
                .failAfter(3)                                      // Bad reads before exclusion, (n) → Builder
                .build();                                          // Validate and create, () → RedundantSensor

        // --- Watch the failure ----------------------------------------------------------
        // The third chip stops answering after four cycles. The fused value stays available
        // throughout. The source turns SUSPECT on its first failed read and EXCLUDED on the
        // third in a row; health() says which one needs attention.
        var poller = new Poller(room, 0.2);                        // Poll periodically, (source, periodS s)
        for (int cycle = 1; cycle <= 8; cycle++) {
            if (cycle == 5) third.failNextWrites(Integer.MAX_VALUE, 0); // Unplug the STDS75
            Reading r = poller.next();                             // Fuse one measurement, () → Reading
            var states = room.health().stream()                    // Get per-source health, () → List<Health>
                    .map(h -> h.state().toString()).toList();
            if (r.quality() == Quality.ERROR) System.out.println(cycle + " " + r.error() + " " + states);
            else System.out.printf("%d %.2f °C %s%n", cycle, Units.celsius(r.value()), states); // Convert for display, (k K) → double °C
        }
    }
}
