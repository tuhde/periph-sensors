package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;
import it.uhde.periph.sensors.Window;

/**
 * Mean of the last {@code n} samples without the {@code k} lowest and {@code k} highest. While
 * the window holds {@code 2k} samples or fewer, the output is the median.
 */
public final class TrimmedMean extends Filter {
    private final Window window;
    private final int k;

    /**
     * @param n window size, {@code >= 1}
     * @param k samples dropped at each end, {@code >= 0}
     */
    public TrimmedMean(int n, int k) {
        window = new Window(n);
        if (k < 0) throw new IllegalArgumentException("k must be >= 0");
        this.k = k;
    }

    @Override
    protected double step(double x, long tMs) {
        window.push(x);
        double[] w = window.sorted();
        if (w.length <= 2L * k) return Window.medianOfSorted(w);
        double sum = 0;
        for (int i = k; i < w.length - k; i++) sum += w[i];
        return sum / (w.length - 2 * k);
    }

    @Override
    public void reset() {
        super.reset();
        window.clear();
    }
}
