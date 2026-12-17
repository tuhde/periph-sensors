package it.uhde.periph.sensors;

/** Unit helpers for display. Stored values are never converted. */
public final class Units {
    private Units() {}

    /** @param k kelvin @return degrees Celsius */
    public static double celsius(double k) {
        return k - 273.15;
    }

    /** @param c degrees Celsius @return kelvin */
    public static double kelvin(double c) {
        return c + 273.15;
    }

    /** @param ratio 0..1 @return percent */
    public static double percent(double ratio) {
        return ratio * 100;
    }

    /** @param pa pascal @return hectopascal */
    public static double hectopascal(double pa) {
        return pa / 100;
    }

    /** @param ratio mol/mol @return parts per million */
    public static double ppm(double ratio) {
        return ratio * 1e6;
    }

    /** @param ratio mol/mol @return parts per billion */
    public static double ppb(double ratio) {
        return ratio * 1e9;
    }

    /** @param kgM3 kg/m³ @return µg/m³ */
    public static double ugPerM3(double kgM3) {
        return kgM3 * 1e9;
    }
}
