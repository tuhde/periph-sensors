package it.uhde.periph.sensors.adapters.temperature;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code MLX90614Minimal}. */
public final class Mlx90614Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Mlx90614Source(MLX90614Minimal driver) {
        super(() -> new double[]{driver.readObjectTemperature()},
                out(Quantity.TEMPERATURE, "object", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Mlx90614Source create(RegisterConnection connection) throws IOException {
        return new Mlx90614Source(new MLX90614Minimal(connection));
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @param address passed to the driver
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Mlx90614Source create(RegisterConnection connection, int address) throws IOException {
        return new Mlx90614Source(new MLX90614Minimal(connection, address));
    }
}
