// Tour of an adapter source: channels, readings, filters, errors. Needs no hardware.
//
// periph's INA260 driver runs on periph's MockConnection, preloaded with the registers of a
// 12 V supply at 0.5 A. With a chip attached, use an I2CConnection instead:
//   var src = Ina260Source.create(new I2CConnection(1, 0x40));

import it.uhde.periph.connection.MockConnection;
import it.uhde.periph.sensors.Ema;
import it.uhde.periph.sensors.Poller;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import it.uhde.periph.sensors.adapters.power.Ina260Source;
import java.io.IOException;
import java.util.HashMap;
import java.util.Map;

public class Complete {
    /** MockConnection addresses bytes; the INA260 has a 16-bit word at each register number. */
    static class Chip extends MockConnection {
        final Map<Integer, Integer> words = new HashMap<>();

        @Override
        public byte[] writeRead(byte[] data, int n) throws IOException {
            byte[] out = super.writeRead(data, n);
            int word = words.getOrDefault(data[0] & 0xFF, 0);
            if (n == 2) {
                out[0] = (byte) (word >> 8);
                out[1] = (byte) word;
            }
            return out;
        }
    }

    public static void main(String[] args) throws IOException {
        var chip = new Chip();
        chip.words.put(0xFE, 0x5449);                              // Manufacturer ID
        chip.words.put(0xFF, 0x2270);                              // Die ID

        var src = Ina260Source.create(chip);                       // Construct driver and source, (connection) → Ina260Source
        // new Ina260Source(driver) wraps a driver you constructed yourself instead.
        chip.words.put(0x01, 400);                                 // Current: 400 × 1.25 mA
        chip.words.put(0x02, 9600);                                // Bus voltage: 9600 × 1.25 mV
        chip.words.put(0x03, 600);                                 // Power: 600 × 10 mW

        var pairs = src.quantities();                              // List what read() delivers, () → List<Channel>
        // The order is fixed and is also the order of the readings.
        System.out.println(pairs);

        double interval = src.minInterval();                       // Get the shortest measurement interval, () → double s
        // 0 means unrestricted: every read() measures.
        System.out.println("min interval " + interval);

        boolean ready = src.isReady();                             // Check whether read() would wait, () → boolean
        // The periph adapters measure inside read(), so this is always true.
        System.out.println("ready " + ready);

        src.trigger();                                             // Start a measurement, ()
        // A no-op for these sources; present so that all sources share one interface.

        for (Reading r : src.read()) {                             // Measure all channels, () → List<Reading>
            // All readings of one measurement share tMs and are in SI units.
            System.out.println(r);
        }

        ScalarSource voltage = src.channel(Quantity.VOLTAGE);      // Select one value, (quantity[, name]) → ScalarSource
        // Throws an IllegalArgumentException if the source does not provide the pair.
        System.out.println("voltage " + voltage.read().value() + " V");

        ScalarSource current = new Ema(0.2).filter(src.channel(Quantity.CURRENT)); // Smooth one channel, (source) → ScalarSource
        // A filtered channel is itself a ScalarSource.
        var poller = new Poller(current, 0.1);                     // Poll periodically, (source, periodS s)
        // Slot 0 is acquired at once, later slots every periodS without drift.
        for (int i = 0; i < 3; i++) {
            Reading r = poller.next();                             // Wait for the slot and read, () → Reading
            System.out.printf("current %.3f A%n", r.value());
        }

        chip.failNextWrites(Integer.MAX_VALUE, 0);                 // Unplug the chip: every transfer fails from here on
        Reading r = voltage.read();                                // Read while the chip does not answer, () → Reading
        // A driver exception does not propagate: the reading has quality ERROR and an error code.
        System.out.println("failed: " + r.quality() + " " + r.error());

        src.close();                                               // Release the source, ()
        // The periph connection stays open; it belongs to the caller.
        chip.close();
    }
}
