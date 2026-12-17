package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;
import it.uhde.periph.sensors.Window;
import java.util.Arrays;

/** Replaces outliers by the window median and marks them SUSPECT. */
public final class Hampel extends Filter {
    private final Window window;
    private final double nSigma;
    private final double minSigma;

    /** @param n window size, {@code >= 1} */
    public Hampel(int n) {
        this(n, 3, 0);
    }

    /**
     * @param n        window size, {@code >= 1}
     * @param nSigma   threshold in estimated standard deviations, {@code >= 0}
     * @param minSigma lower bound of the estimate, {@code >= 0}; about one step for quantised sensors
     */
    public Hampel(int n, double nSigma, double minSigma) {
        window = new Window(n);
        if (!(nSigma >= 0) || !(minSigma >= 0)) throw new IllegalArgumentException("nSigma and minSigma must be >= 0");
        this.nSigma = nSigma;
        this.minSigma = minSigma;
    }

    @Override
    protected double step(double x, long tMs) {
        window.push(x);
        double[] w = window.sorted();
        double m = Window.medianOfSorted(w);
        for (int i = 0; i < w.length; i++) w[i] = Math.abs(w[i] - m);
        Arrays.sort(w);
        double s = Math.max(1.4826 * Window.medianOfSorted(w), minSigma);
        boolean outlier = w.length >= 3 && Math.abs(x - m) > nSigma * s;
        setSuspect(outlier);
        return outlier ? m : x;
    }

    @Override
    public void reset() {
        super.reset();
        window.clear();
    }
}
