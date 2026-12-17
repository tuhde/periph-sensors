package it.uhde.periph.sensors.adapters.imu;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.imu.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code BNO055Full}. */
public final class Bno055Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Bno055Source(BNO055Full driver) {
        super(() -> concat(driver.acceleration(), driver.magneticField()),
                out(Quantity.ACCELERATION, "", Conversion.SI),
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
    public static Bno055Source create(RegisterConnection connection) throws IOException {
        return new Bno055Source(new BNO055Full(connection));
    }
}
