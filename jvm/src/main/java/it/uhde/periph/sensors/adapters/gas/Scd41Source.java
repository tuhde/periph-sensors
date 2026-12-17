package it.uhde.periph.sensors.adapters.gas;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gas.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Scd41Minimal}. */
public final class Scd41Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Scd41Source(Scd41Minimal driver) {
        super(() -> scd(driver.read()),
                out(Quantity.CO2, "", Conversion.PPM),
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
    public static Scd41Source create(Connection connection) throws IOException {
        Scd41Minimal driver = new Scd41Minimal(connection);
        driver.init();
        return new Scd41Source(driver);
    }

    @Override
    public double minInterval() {
        return 5;
    }

    private static double[] scd(Scd41Minimal.Measurement m) {
        return new double[]{m.co2Ppm(), m.temperatureC(), m.humidityRh()};
    }
}
