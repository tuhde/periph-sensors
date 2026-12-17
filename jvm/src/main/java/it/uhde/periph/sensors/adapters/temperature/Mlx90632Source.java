package it.uhde.periph.sensors.adapters.temperature;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.temperature.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Mlx90632Minimal}. */
public final class Mlx90632Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Mlx90632Source(Mlx90632Minimal driver) {
        super(() -> driver.read(),
                out(Quantity.TEMPERATURE, "object", Conversion.C),
                out(Quantity.TEMPERATURE, "ambient", Conversion.C));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Mlx90632Source create(RegisterConnection connection) throws IOException {
        Mlx90632Minimal driver = new Mlx90632Minimal(connection);
        driver.init();
        return new Mlx90632Source(driver);
    }
}
