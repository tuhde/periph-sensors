package it.uhde.periph.sensors.adapters.environmental;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.environmental.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code AM2320Minimal}. */
public final class Am2320Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Am2320Source(AM2320Minimal driver) {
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
    public static Am2320Source create(Connection connection) throws IOException {
        return new Am2320Source(new AM2320Minimal(connection));
    }

    @Override
    public double minInterval() {
        return 2;
    }
}
