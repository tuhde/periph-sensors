package it.uhde.periph.sensors.adapters.gyroscope;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gyroscope.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code ITG3200Minimal}. */
public final class Itg3200Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Itg3200Source(ITG3200Minimal driver) {
        super(() -> driver.readGyro(),
                out(Quantity.ANGULAR_RATE, "", Conversion.DPS));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Itg3200Source create(RegisterConnection connection) throws IOException {
        return new Itg3200Source(new ITG3200Minimal(connection));
    }
}
