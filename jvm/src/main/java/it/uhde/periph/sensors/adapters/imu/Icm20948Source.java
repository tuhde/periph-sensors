package it.uhde.periph.sensors.adapters.imu;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.imu.*;
import it.uhde.periph.connection.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/**
 * Source for periph's {@code ICM20948Minimal}. The magnetometer is included when a
 * {@code ICM20948Full} driver on which {@code enableMag} was called is wrapped.
 */
public final class Icm20948Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Icm20948Source(ICM20948Minimal driver) {
        super(() -> new double[0]);
        Objects.requireNonNull(driver, "driver");
        List<Output> outputs = new ArrayList<>(List.of(
                out(Quantity.ACCELERATION, "", Conversion.SI),
                out(Quantity.ANGULAR_RATE, "", Conversion.SI)));
        if (driver instanceof ICM20948Full full && magEnabled(full)) {
            outputs.add(out(Quantity.MAGNETIC_FLUX, "", Conversion.UT));
            setOutputs(() -> concat(concat(full.accel(), full.gyro()), full.mag()), outputs);
        } else {
            setOutputs(() -> concat(driver.accel(), driver.gyro()), outputs);
        }
    }

    // periph has no accessor for this state, but mag() refuses with IllegalStateException
    // before it touches the bus. Any other outcome means the magnetometer is enabled.
    private static boolean magEnabled(ICM20948Full driver) {
        try {
            driver.mag();
        } catch (IllegalStateException e) {
            return false;
        } catch (IOException e) {
            return true;
        }
        return true;
    }

    /**
     * Constructs the Minimal driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed
     */
    public static Icm20948Source create(RegisterConnection connection) throws IOException {
        return new Icm20948Source(new ICM20948Minimal(connection));
    }
}
