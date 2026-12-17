package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;
import it.uhde.periph.sensors.Ticks;
import it.uhde.periph.sensors.Window;

/** Least-squares slope, per second, of the last {@code n} samples. */
public final class Trend extends Filter {
    private final Window window;
    private final long[] times;

    /** @param n window size, {@code >= 1} */
    public Trend(int n) {
        window = new Window(n);
        times = new long[n];
    }

    @Override
    protected double step(double x, long tMs) {
        times[window.position()] = tMs;
        window.push(x);
        int c = window.count();
        if (c < 2) return 0;
        long oldest = times[c == window.size() ? window.position() : 0];
        double mt = 0;
        double mx = 0;
        for (int i = 0; i < c; i++) {
            mt += Ticks.ticksDiff(times[i], oldest) / 1000.0;
            mx += window.get(i);
        }
        mt /= c;
        mx /= c;
        double num = 0;
        double den = 0;
        for (int i = 0; i < c; i++) {
            double dt = Ticks.ticksDiff(times[i], oldest) / 1000.0 - mt;
            num += dt * (window.get(i) - mx);
            den += dt * dt;
        }
        return den != 0 ? num / den : 0;
    }

    @Override
    public void reset() {
        super.reset();
        window.clear();
    }
}
