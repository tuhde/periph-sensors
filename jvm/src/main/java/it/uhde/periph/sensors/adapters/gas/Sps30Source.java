package it.uhde.periph.sensors.adapters.gas;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gas.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Sps30Minimal}. */
public final class Sps30Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Sps30Source(Sps30Minimal driver) {
        super(() -> sps30(driver),
                out(Quantity.PM_MASS, "pm1", Conversion.UGM3),
                out(Quantity.PM_MASS, "pm2_5", Conversion.UGM3),
                out(Quantity.PM_MASS, "pm4", Conversion.UGM3),
                out(Quantity.PM_MASS, "pm10", Conversion.UGM3));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Sps30Source create(Connection connection) throws IOException {
        Sps30Minimal driver = new Sps30Minimal(connection);
        driver.init();
        return new Sps30Source(driver);
    }

    @Override
    public double minInterval() {
        return 1;
    }

    private static double[] sps30(Sps30Minimal driver) throws IOException {
        Sps30Minimal.Mass m = driver.read();
        return new double[]{m.pm1_0(), m.pm2_5(), m.pm4_0(), m.pm10()};
    }
}
