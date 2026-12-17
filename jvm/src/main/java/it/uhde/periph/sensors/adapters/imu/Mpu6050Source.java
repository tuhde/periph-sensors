package it.uhde.periph.sensors.adapters.imu;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.imu.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code MPU6050Minimal}. */
public final class Mpu6050Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Mpu6050Source(MPU6050Minimal driver) {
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
    public static Mpu6050Source create(RegisterConnection connection) throws IOException {
        return new Mpu6050Source(new MPU6050Minimal(connection));
    }
}
