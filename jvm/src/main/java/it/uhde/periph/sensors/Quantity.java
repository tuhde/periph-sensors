package it.uhde.periph.sensors;

/** Physical quantities. Values are always in the SI unit given here. */
public enum Quantity {
    /** K */
    TEMPERATURE,
    /** ratio 0..1 */
    HUMIDITY_REL,
    /** Pa */
    PRESSURE,
    /** lx */
    ILLUMINANCE,
    /** W/m² */
    IRRADIANCE,
    /** m/s², vector (x, y, z) */
    ACCELERATION(true),
    /** rad/s, vector (x, y, z) */
    ANGULAR_RATE(true),
    /** T (flux density), vector (x, y, z) */
    MAGNETIC_FLUX(true),
    /** m */
    DISTANCE,
    /** V */
    VOLTAGE,
    /** A */
    CURRENT,
    /** W */
    POWER,
    /** J */
    ENERGY,
    /** mol/mol */
    CO2,
    /** mol/mol */
    TVOC,
    /** kg/m³ */
    TVOC_MASS,
    /** kg/m³ */
    PM_MASS,
    /** ratio 0..1 */
    CHARGE_STATE;

    private final boolean vector;

    Quantity() {
        this(false);
    }

    Quantity(boolean vector) {
        this.vector = vector;
    }

    /** @return true if a reading of this quantity holds a 3-vector */
    public boolean isVector() {
        return vector;
    }
}
