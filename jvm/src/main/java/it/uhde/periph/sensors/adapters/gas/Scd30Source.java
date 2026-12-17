package it.uhde.periph.sensors.adapters.gas;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gas.*;
import it.uhde.periph.connection.Connection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Scd30Minimal}. */
public final class Scd30Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Scd30Source(Scd30Minimal driver) {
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
    public static Scd30Source create(Connection connection) throws IOException {
        Scd30Minimal driver = new Scd30Minimal(connection);
        driver.init();
        return new Scd30Source(driver);
    }

    @Override
    public double minInterval() {
        return 2;
    }

    private static double[] scd(Scd30Minimal.Measurement m) {
        return new double[]{m.co2Ppm(), m.temperatureC(), m.humidityRh()};
    }
}
