package it.uhde.periph.sensors.adapters.accelerometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.accelerometer.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code MMA8451QMinimal}. */
public final class Mma8451qSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Mma8451qSource(MMA8451QMinimal driver) {
        super(() -> driver.read(),
                out(Quantity.ACCELERATION, "", Conversion.G));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Mma8451qSource create(RegisterConnection connection) throws IOException {
        return new Mma8451qSource(new MMA8451QMinimal(connection));
    }
}
