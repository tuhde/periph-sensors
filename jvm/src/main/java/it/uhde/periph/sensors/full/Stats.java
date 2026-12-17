package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Filter;

/** Running statistics (Welford). The output is the input. */
public final class Stats extends Filter {
    private long count;
    private double mean;
    private double m2;
    private double min = Double.NaN;
    private double max = Double.NaN;

    @Override
    protected double step(double x, long tMs) {
        count++;
        double d = x - mean;
        mean += d / count;
        m2 += d * (x - mean);
        min = count == 1 ? x : Math.min(min, x);
        max = count == 1 ? x : Math.max(max, x);
        return x;
    }

    /** @return number of samples */
    public long count() {
        return count;
    }

    /** @return mean of the samples; 0 before the first */
    public double mean() {
        return mean;
    }

    /** @return sample variance ({@code n − 1}); 0 for fewer than two samples */
    public double variance() {
        return count > 1 ? m2 / (count - 1) : 0;
    }

    /** @return smallest sample; NaN before the first */
    public double min() {
        return min;
    }

    /** @return largest sample; NaN before the first */
    public double max() {
        return max;
    }

    @Override
    public void reset() {
        super.reset();
        count = 0;
        mean = 0;
        m2 = 0;
        min = Double.NaN;
        max = Double.NaN;
    }
}
