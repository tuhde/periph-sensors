package it.uhde.periph.sensors.adapters.imu;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.imu.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code QMI8658AMinimal}. */
public final class Qmi8658aSource extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Qmi8658aSource(QMI8658AMinimal driver) {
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
    public static Qmi8658aSource create(RegisterConnection connection) throws IOException {
        return new Qmi8658aSource(new QMI8658AMinimal(connection));
    }
}
