package it.uhde.periph.sensors.adapters.temperature;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code TMP117Minimal}. */
public final class Tmp117Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Tmp117Source(TMP117Minimal driver) {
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
    public static Tmp117Source create(RegisterConnection connection) throws IOException {
        return new Tmp117Source(new TMP117Minimal(connection));
    }
}
