package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;
import it.uhde.periph.sensors.Window;

/** Arithmetic mean of the last {@code n} samples. */
public final class Mean extends Filter {
    private final Window window;

    /** @param n window size, {@code >= 1} */
    public Mean(int n) {
        window = new Window(n);
    }

    @Override
    protected double step(double x, long tMs) {
        window.push(x);
        double sum = 0;
        for (int i = 0; i < window.count(); i++) sum += window.get(i);
        return sum / window.count();
    }

    @Override
    public void reset() {
        super.reset();
        window.clear();
    }
}
