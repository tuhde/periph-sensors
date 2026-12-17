package it.uhde.periph.sensors;

/**
 * Time helpers. The JVM's monotonic clock does not wrap in practice, so these are plain
 * arithmetic; they exist for parity with the other ports.
 */
public final class Ticks {
    private Ticks() {}

    /** @return current monotonic time in ms */
    public static long ticksMs() {
        return Math.floorDiv(System.nanoTime(), 1_000_000L);
    }

    /**
     * @param t  a time in ms
     * @param ms the shift in ms
     * @return {@code t} shifted by {@code ms}
     */
    public static long ticksAdd(long t, long ms) {
        return t + ms;
    }

    /**
     * @param a a time in ms
     * @param b another time in ms
     * @return signed {@code a - b} in ms
     */
    public static long ticksDiff(long a, long b) {
        return a - b;
    }
}
