package it.uhde.periph.sensors.adapters.pressure;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.pressure.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Bmp581Minimal}. */
public final class Bmp581Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Bmp581Source(Bmp581Minimal driver) {
        super(() -> new double[]{driver.pressure(), driver.temperature()},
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
    public static Bmp581Source create(RegisterConnection connection) throws IOException {
        return new Bmp581Source(new Bmp581Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param addr passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Bmp581Source create(RegisterConnection connection, int addr) throws IOException {
        return new Bmp581Source(new Bmp581Minimal(connection, addr));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param addr passed to the driver
     * @param busType passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Bmp581Source create(RegisterConnection connection, int addr, int busType) throws IOException {
        return new Bmp581Source(new Bmp581Minimal(connection, addr, busType));
    }
}
