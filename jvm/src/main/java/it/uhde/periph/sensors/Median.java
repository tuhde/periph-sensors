package it.uhde.periph.sensors;

/**
 * Median of the last {@code n} samples (of the samples available while fewer have arrived). An
 * even count gives the mean of the two middle values.
 */
public final class Median extends Filter {
    private final Window window;

    /** @param n window size, {@code >= 1} */
    public Median(int n) {
        window = new Window(n);
    }

    @Override
    protected double step(double x, long tMs) {
        window.push(x);
        return Window.medianOfSorted(window.sorted());
    }

    @Override
    public void reset() {
        super.reset();
        window.clear();
    }
}
