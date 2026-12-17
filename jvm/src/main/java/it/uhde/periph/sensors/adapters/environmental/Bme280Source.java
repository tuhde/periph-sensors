package it.uhde.periph.sensors.adapters.environmental;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.environmental.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Bme280Minimal}. */
public final class Bme280Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Bme280Source(Bme280Minimal driver) {
        super(() -> new double[]{driver.temperature(), driver.humidity(), driver.pressure()},
                out(Quantity.TEMPERATURE, "", Conversion.C),
                out(Quantity.HUMIDITY_REL, "", Conversion.PCT),
                out(Quantity.PRESSURE, "", Conversion.HPA));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Bme280Source create(RegisterConnection connection) throws IOException {
        return new Bme280Source(new Bme280Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param addr passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Bme280Source create(RegisterConnection connection, int addr) throws IOException {
        return new Bme280Source(new Bme280Minimal(connection, addr));
    }
}
