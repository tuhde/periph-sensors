package it.uhde.periph.sensors.adapters.light;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.light.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Tsl2591Minimal}. */
public final class Tsl2591Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Tsl2591Source(Tsl2591Minimal driver) {
        super(() -> new double[]{driver.read()},
                out(Quantity.ILLUMINANCE, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Tsl2591Source create(RegisterConnection connection) throws IOException {
        return new Tsl2591Source(new Tsl2591Minimal(connection));
    }
}
