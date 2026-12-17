package it.uhde.periph.sensors.adapters.pressure;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Ms5611Minimal}. */
public final class Ms5611Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ms5611Source(Ms5611Minimal driver) {
        super(() -> swap(driver.read()),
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
    public static Ms5611Source create(Connection connection) throws IOException {
        Ms5611Minimal driver = new Ms5611Minimal(connection);
        driver.init();
        return new Ms5611Source(driver);
    }

    private static double[] swap(double[] temperatureFirst) {
        return new double[]{temperatureFirst[1], temperatureFirst[0]};
    }
}
