package it.uhde.periph.sensors;

/** Stale detection. */
public final class Errors {
    private Errors() {}

    /**
     * @param reading     the reading to check
     * @param nowMs       current time in the domain of {@link Ticks#ticksMs()}
     * @param staleAfterS largest accepted age in seconds
     * @return true if the age of the reading exceeds {@code staleAfterS}
     */
    public static boolean isStale(Reading reading, long nowMs, double staleAfterS) {
        return Ticks.ticksDiff(nowMs, reading.tMs()) > staleAfterS * 1000;
    }
}
