package it.uhde.periph.sensors.adapters.humidity;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.humidity.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code HS40xxMinimal}. */
public final class Hs40xxSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Hs40xxSource(HS40xxMinimal driver) {
        super(() -> driver.read(),
                out(Quantity.TEMPERATURE, "", Conversion.C),
                out(Quantity.HUMIDITY_REL, "", Conversion.PCT));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Hs40xxSource create(Connection connection) throws IOException {
        return new Hs40xxSource(new HS40xxMinimal(connection));
    }
}
