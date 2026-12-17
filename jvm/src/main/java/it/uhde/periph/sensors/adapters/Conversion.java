package it.uhde.periph.sensors.adapters;

/** Conversions from the unit a periph driver returns to SI: {@code scale · raw + offset}. */
public enum Conversion {
    SI(1, 0),
    C(1, 273.15),
    PCT(0.01, 0),
    HPA(100, 0),
    G(9.80665, 0),
    DPS(Math.PI / 180, 0),
    UT(1e-6, 0),
    MM(0.001, 0),
    WH(3600, 0),
    PPM(1e-6, 0),
    PPB(1e-9, 0),
    UGM3(1e-9, 0),
    MGM3(1e-6, 0);

    private final double scale;
    private final double offset;

    Conversion(double scale, double offset) {
        this.scale = scale;
        this.offset = offset;
    }

    /**
     * @param raw a value in the driver's unit
     * @return the value in SI
     */
    public double apply(double raw) {
        return raw * scale + offset;
    }
}
