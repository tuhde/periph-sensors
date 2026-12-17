package it.uhde.periph.sensors.adapters.light;

import static it.uhde.periph.sensors.adapters.ChipSource.*;

import it.uhde.periph.chips.light.*;
import it.uhde.periph.connection.*;
import it.uhde.periph.sensors.*;
import it.uhde.periph.sensors.adapters.ChipSource;
import it.uhde.periph.sensors.adapters.Conversion;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/** Source for periph's {@code Veml6070Full}: UVA irradiance on channel {@code "uva"}. */
public final class Veml6070Source extends ChipSource {
    private static final double DEFAULT_RSET_KOHM = 300;

    /**
     * Wraps an existing driver on a board with a 300 kΩ RSET resistor.
     *
     * @param driver an initialised driver
     */
    public Veml6070Source(Veml6070Full driver) {
        this(driver, DEFAULT_RSET_KOHM);
    }

    /**
     * Wraps an existing driver.
     *
     * @param driver   an initialised driver
     * @param rsetKohm the RSET resistor in kΩ, {@code > 0}
     */
    public Veml6070Source(Veml6070Full driver, double rsetKohm) {
        super(() -> new double[]{driver.readIrradiance(rsetKohm)},
                out(Quantity.IRRADIANCE, "uva", Conversion.SI));
        Objects.requireNonNull(driver, "driver");
        if (!(rsetKohm > 0)) throw new IllegalArgumentException("rsetKohm must be > 0");
    }

    /**
     * Constructs the driver for a board with a 300 kΩ RSET resistor.
     *
     * @param connection    connection to the command / LSB address
     * @param connectionMsb connection to the MSB address
     * @return the source
     * @throws IOException if the driver cannot be initialised
     */
    public static Veml6070Source create(Connection connection, Connection connectionMsb) throws IOException {
        return create(connection, connectionMsb, DEFAULT_RSET_KOHM);
    }

    /**
     * Constructs the driver.
     *
     * @param connection    connection to the command / LSB address
     * @param connectionMsb connection to the MSB address
     * @param rsetKohm      the RSET resistor in kΩ, {@code > 0}
     * @return the source
     * @throws IOException if the driver cannot be initialised
     */
    public static Veml6070Source create(Connection connection, Connection connectionMsb, double rsetKohm)
            throws IOException {
        Veml6070Full driver = new Veml6070Full(connection, connectionMsb);
        driver.init();
        return new Veml6070Source(driver, rsetKohm);
    }
}
