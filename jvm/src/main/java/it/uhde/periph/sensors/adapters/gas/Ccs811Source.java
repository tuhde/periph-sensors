package it.uhde.periph.sensors.adapters.gas;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.gas.*;
import it.uhde.periph.connection.RegisterConnection;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;

/** Source for periph's {@code Ccs811Minimal}. */
public final class Ccs811Source extends ChipSource {
    /**
     * Wraps an existing driver.
     *
     * @param driver an initialised driver, Minimal or Full
     */
    public Ccs811Source(Ccs811Minimal driver) {
        super(() -> ccs811(driver),
                out(Quantity.CO2, "equivalent", Conversion.PPM),
                out(Quantity.TVOC, "", Conversion.PPB));
        java.util.Objects.requireNonNull(driver, "driver");
    }

    /**
     * Constructs the driver on a connection.
     *
     * @param connection a periph connection; stays owned by the caller
     * @return the source
     * @throws IOException if the driver cannot be constructed or initialised
     */
    public static Ccs811Source create(RegisterConnection connection) throws IOException {
        Ccs811Minimal driver = new Ccs811Minimal(connection);
        driver.init();
        return new Ccs811Source(driver);
    }

    @Override
    public double minInterval() {
        return 1;
    }

    private static double[] ccs811(Ccs811Minimal driver) throws IOException {
        Ccs811Minimal.Measurement m = driver.read();
        return new double[]{m.eco2Ppm(), m.tvocPpb()};
    }
}
