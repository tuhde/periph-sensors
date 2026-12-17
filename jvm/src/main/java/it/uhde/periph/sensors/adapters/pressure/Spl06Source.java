package it.uhde.periph.sensors.adapters.pressure;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Spl06Minimal}. */
public final class Spl06Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Spl06Source(Spl06Minimal driver) {
        super(() -> spl06(driver),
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
    public static Spl06Source create(RegisterConnection connection) throws IOException {
        Spl06Minimal driver = new Spl06Minimal(connection);
        driver.init();
        return new Spl06Source(driver);
    }

    private static double[] spl06(Spl06Minimal driver) throws IOException {
        Spl06Minimal.Measurement m = driver.read();
        return new double[]{m.pressurePa(), m.temperatureC()};
    }
}
