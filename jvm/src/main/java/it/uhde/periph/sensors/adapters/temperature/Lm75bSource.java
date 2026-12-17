package it.uhde.periph.sensors.adapters.temperature;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code LM75BMinimal}. */
public final class Lm75bSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lm75bSource(LM75BMinimal driver) {
        super(() -> new double[]{driver.readTemperature()},
                out(Quantity.TEMPERATURE, "", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lm75bSource create(RegisterConnection connection) throws IOException {
        return new Lm75bSource(new LM75BMinimal(connection));
    }
}
