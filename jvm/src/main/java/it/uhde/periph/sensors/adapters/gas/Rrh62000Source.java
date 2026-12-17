package it.uhde.periph.sensors.adapters.gas;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gas.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Rrh62000Minimal}. */
public final class Rrh62000Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Rrh62000Source(Rrh62000Minimal driver) {
        super(() -> rrh62000(driver),
                out(Quantity.PM_MASS, "pm1", Conversion.UGM3),
                out(Quantity.PM_MASS, "pm2_5", Conversion.UGM3),
                out(Quantity.PM_MASS, "pm10", Conversion.UGM3),
                out(Quantity.TVOC_MASS, "", Conversion.UGM3),
                out(Quantity.CO2, "equivalent", Conversion.PPM),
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
    public static Rrh62000Source create(RegisterConnection connection) throws IOException {
        Rrh62000Minimal driver = new Rrh62000Minimal(connection);
        driver.init();
        return new Rrh62000Source(driver);
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param accessIntervalMs passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Rrh62000Source create(RegisterConnection connection, long accessIntervalMs) throws IOException {
        Rrh62000Minimal driver = new Rrh62000Minimal(connection, accessIntervalMs);
        driver.init();
        return new Rrh62000Source(driver);
    }

    @Override
    public double minInterval() {
        return 1;
    }

    private static double[] rrh62000(Rrh62000Minimal driver) throws IOException {
        Rrh62000Minimal.Measurement m = driver.read();
        return new double[]{m.pm1UgM3(), m.pm2_5UgM3(), m.pm10UgM3(), m.tvoc(), m.eco2Ppm(),
                m.temperatureC(), m.humidityRh()};
    }
}
