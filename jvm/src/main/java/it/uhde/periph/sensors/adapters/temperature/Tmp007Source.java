package it.uhde.periph.sensors.adapters.temperature;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code TMP007Minimal}. */
public final class Tmp007Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Tmp007Source(TMP007Minimal driver) {
        super(() -> new double[]{driver.objectTemperature(), driver.dieTemperature()},
                out(Quantity.TEMPERATURE, "object", Conversion.C),
                out(Quantity.TEMPERATURE, "die", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Tmp007Source create(RegisterConnection connection) throws IOException {
        return new Tmp007Source(new TMP007Minimal(connection));
    }
}
