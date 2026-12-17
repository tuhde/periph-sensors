package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Quality;

/** Emits the mean of every {@code m} samples, stamped with the time of the newest. */
public final class Decimate extends RateChanger {
    private final int m;
    private double sum;
    private int count;
    private Quality quality = Quality.OK;
    private Emitted ready;

    /** @param m samples per output, {@code >= 1} */
    public Decimate(int m) {
        if (m < 1) throw new IllegalArgumentException("m must be >= 1");
        this.m = m;
    }

    @Override
    void feed(double x, long tMs, Quality q) {
        sum += x;
        count++;
        quality = Quality.worst(quality, q);
        if (count == m) {
            ready = new Emitted(tMs, sum / m, quality);
            sum = 0;
            count = 0;
            quality = Quality.OK;
        }
    }

    @Override
    Emitted pop() {
        Emitted e = ready;
        ready = null;
        return e;
    }

    @Override
    public void reset() {
        sum = 0;
        count = 0;
        quality = Quality.OK;
        ready = null;
    }
}
