package it.uhde.periph.sensors.adapters.pressure;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Lps33hwMinimal}. */
public final class Lps33hwSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lps33hwSource(Lps33hwMinimal driver) {
        super(() -> new double[]{driver.pressure(), driver.temperature()},
                out(Quantity.PRESSURE, "", Conversion.SI),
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
    public static Lps33hwSource create(RegisterConnection connection) throws IOException {
        return new Lps33hwSource(new Lps33hwMinimal(connection));
    }
}
