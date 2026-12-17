package it.uhde.periph.sensors.adapters.magnetometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.magnetometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code AK8975Minimal}. */
public final class Ak8975Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ak8975Source(AK8975Minimal driver) {
        super(() -> driver.readField(),
                out(Quantity.MAGNETIC_FLUX, "", Conversion.UT));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ak8975Source create(RegisterConnection connection) throws IOException {
        AK8975Minimal driver = new AK8975Minimal(connection);
        driver.init();
        return new Ak8975Source(driver);
    }
}
