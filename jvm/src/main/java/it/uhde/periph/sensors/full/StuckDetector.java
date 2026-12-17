package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Quality;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import it.uhde.periph.sensors.Window;
import it.uhde.periph.sensors.WrappedSource;

/**
 * Marks readings SUSPECT while the last {@code n} non-error values lie within {@code epsilon}
 * of each other. Like a filter, it is applied to a source:
 * {@code new StuckDetector(20).filter(source)}.
 */
public final class StuckDetector {
    private final int n;
    private final double epsilon;

    /** @param n number of values that must agree exactly, {@code >= 2} */
    public StuckDetector(int n) {
        this(n, 0);
    }

    /**
     * @param n       number of values that must agree, {@code >= 2}
     * @param epsilon largest spread (max − min) that still counts as stuck, {@code >= 0}
     */
    public StuckDetector(int n, double epsilon) {
        if (n < 2) throw new IllegalArgumentException("n must be >= 2");
        if (!(epsilon >= 0)) throw new IllegalArgumentException("epsilon must be >= 0");
        this.n = n;
        this.epsilon = epsilon;
    }

    /**
     * @param source the source to watch; each wrapped source has its own history
     * @return the watched source
     */
    public ScalarSource filter(ScalarSource source) {
        Window window = new Window(n);
        return new WrappedSource(source) {
            @Override
            protected Reading sample(Reading r) {
                if (r.quality() == Quality.ERROR || Double.isNaN(r.value())) return r;
                window.push(r.value());
                if (window.count() < n) return r;
                double[] w = window.sorted();
                return w[n - 1] - w[0] <= epsilon ? r.withQuality(Quality.worst(r.quality(), Quality.SUSPECT)) : r;
            }
        };
    }
}
