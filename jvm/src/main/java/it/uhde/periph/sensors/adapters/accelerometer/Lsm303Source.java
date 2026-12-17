package it.uhde.periph.sensors.adapters.accelerometer;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.accelerometer.*;
import it.uhde.periph.connection.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/** Source for periph's {@code LSM303Minimal}: acceleration and magnetic flux density. */
public final class Lsm303Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Lsm303Source(LSM303Minimal driver) {
        super(() -> concat(driver.readAcceleration(), driver.readMagnetic()),
                out(Quantity.ACCELERATION, "", Conversion.G),
                out(Quantity.MAGNETIC_FLUX, "", Conversion.UT));
        Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver. The accelerometer and the magnetometer have their own addresses.
     *
     * @param accelConnection connection to the accelerometer
     * @param magConnection   connection to the magnetometer
     * @return the source
     * @throws IOException if the driver cannot be constructed
     */
    public static Lsm303Source create(RegisterConnection accelConnection, RegisterConnection magConnection)
            throws IOException {
        return new Lsm303Source(new LSM303Minimal(accelConnection, magConnection));
    }
}
