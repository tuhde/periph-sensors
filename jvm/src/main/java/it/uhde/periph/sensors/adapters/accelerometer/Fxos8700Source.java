package it.uhde.periph.sensors.adapters.accelerometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.accelerometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code FXOS8700Minimal}. */
public final class Fxos8700Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Fxos8700Source(FXOS8700Minimal driver) {
        super(() -> concat(driver.readAccel(), driver.readMag()),
                out(Quantity.ACCELERATION, "", Conversion.G),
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
    public static Fxos8700Source create(RegisterConnection connection) throws IOException {
        return new Fxos8700Source(new FXOS8700Minimal(connection));
    }
}
