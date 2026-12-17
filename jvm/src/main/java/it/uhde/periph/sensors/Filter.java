package it.uhde.periph.sensors;

/**
 * A filter with one output per sample. Subclasses implement {@link #step} and {@link #reset},
 * and call {@link #setSuspect} when an output must be marked {@link Quality#SUSPECT}.
 */
public abstract class Filter {
    private boolean suspect;

    /**
     * Consumes one sample. NaN returns NaN and leaves the state alone.
     *
     * @param x   the sample
     * @param tMs its time in ms
     * @return the output
     */
    public final double update(double x, long tMs) {
        return Double.isNaN(x) ? x : step(x, tMs);
    }

    /**
     * @param x   the sample, never NaN
     * @param tMs its time in ms
     * @return the output
     */
    protected abstract double step(double x, long tMs);

    /** Returns to the initial state. */
    public void reset() {
        suspect = false;
    }

    /** @return true if the output of the last update must be marked SUSPECT */
    public final boolean suspect() {
        return suspect;
    }

    /** @param suspect whether the output of the current update must be marked SUSPECT */
    protected final void setSuspect(boolean suspect) {
        this.suspect = suspect;
    }

    /**
     * @param source the source to filter
     * @return a source that delivers the filtered readings of {@code source}
     */
    public ScalarSource filter(ScalarSource source) {
        return new WrappedSource(source) {
            @Override
            protected Reading sample(Reading r) {
                if (r.quality() == Quality.ERROR) return r;
                double y = update(r.value(), r.tMs());
                Reading out = r.withValue(y);
                return suspect && !Double.isNaN(y) ? out.withQuality(Quality.worst(r.quality(), Quality.SUSPECT)) : out;
            }
        };
    }
}
