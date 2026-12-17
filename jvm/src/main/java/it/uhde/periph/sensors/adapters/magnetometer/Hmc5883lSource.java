package it.uhde.periph.sensors.adapters.magnetometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.magnetometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Hmc5883lMinimal}. */
public final class Hmc5883lSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Hmc5883lSource(Hmc5883lMinimal driver) {
        super(() -> unbox(driver.magneticField()),
                out(Quantity.MAGNETIC_FLUX, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Hmc5883lSource create(RegisterConnection connection) throws IOException {
        return new Hmc5883lSource(new Hmc5883lMinimal(connection));
    }
}
