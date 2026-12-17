package it.uhde.periph.sensors.adapters.imu;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.imu.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code LSM6DSLMinimal}. */
public final class Lsm6dslSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lsm6dslSource(LSM6DSLMinimal driver) {
        super(() -> concat(driver.accel(), driver.gyro()),
                out(Quantity.ACCELERATION, "", Conversion.SI),
                out(Quantity.ANGULAR_RATE, "", Conversion.SI));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Lsm6dslSource create(RegisterConnection connection) throws IOException {
        return new Lsm6dslSource(new LSM6DSLMinimal(connection));
    }
}
