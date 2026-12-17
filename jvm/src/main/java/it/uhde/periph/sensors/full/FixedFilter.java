package it.uhde.periph.sensors.full;

/**
 * An integer filter for samples in a caller-chosen unit (for example mK). One output per sample.
 */
public abstract class FixedFilter {
    /**
     * @param x   the sample
     * @param tMs its time in ms
     * @return the output
     */
    public abstract int update(int x, long tMs);

    /** Returns to the initial state. */
    public abstract void reset();
}
