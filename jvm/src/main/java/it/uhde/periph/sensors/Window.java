package it.uhde.periph.sensors;

import java.util.Arrays;

/** Ring buffer of the last {@code n} samples, for windowed filters. */
public final class Window {
    private final double[] ring;
    private int pos;
    private int count;

    /** @param n capacity, {@code >= 1} */
    public Window(int n) {
        if (n < 1) throw new IllegalArgumentException("n must be >= 1");
        ring = new double[n];
    }

    /** @param x the newest sample; the oldest is dropped once the window is full */
    public void push(double x) {
        ring[pos] = x;
        pos = (pos + 1) % ring.length;
        if (count < ring.length) count++;
    }

    /** @return number of samples held */
    public int count() {
        return count;
    }

    /** @return capacity */
    public int size() {
        return ring.length;
    }

    /** @return index in storage order that the next sample will be written to */
    public int position() {
        return pos;
    }

    /** @param i index in storage order, {@code < count()} @return that sample */
    public double get(int i) {
        return ring[i];
    }

    /** @return a sorted copy of the samples held */
    public double[] sorted() {
        double[] w = Arrays.copyOf(ring, count);
        Arrays.sort(w);
        return w;
    }

    /** Drops all samples. */
    public void clear() {
        pos = 0;
        count = 0;
    }

    /**
     * @param sorted a non-empty sorted array
     * @return its median; the mean of the two middle values for an even length
     */
    public static double medianOfSorted(double[] sorted) {
        int mid = sorted.length / 2;
        return sorted.length % 2 == 1 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2;
    }
}
