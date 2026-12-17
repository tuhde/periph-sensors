package it.uhde.periph.sensors;

/** Quality of a reading, declared from best to worst. */
public enum Quality {
    OK, SUSPECT, STALE, ERROR;

    /**
     * @param a a quality
     * @param b another quality
     * @return the worse of the two
     */
    public static Quality worst(Quality a, Quality b) {
        return a.compareTo(b) >= 0 ? a : b;
    }
}
