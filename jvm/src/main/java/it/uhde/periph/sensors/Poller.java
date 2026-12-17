package it.uhde.periph.sensors;

import java.util.ArrayDeque;
import java.util.Deque;
import java.util.Iterator;
import java.util.NoSuchElementException;
import java.util.Objects;
import java.util.function.LongSupplier;

/**
 * Iterates over the readings of a source at a fixed, drift-free period:
 * {@code for (Reading r : new Poller(source, 1.0)) { ... }}.
 *
 * <p>A {@link Sensor} yields all its readings per slot, one by one, in the order of
 * {@link Source#quantities()}. Iteration ends only when the thread is interrupted.
 */
public final class Poller implements Iterator<Reading>, Iterable<Reading> {
    /** Blocks for a number of milliseconds. */
    @FunctionalInterface
    public interface Sleeper {
        /**
         * @param ms how long to block
         * @throws InterruptedException if the thread is interrupted
         */
        void sleep(long ms) throws InterruptedException;
    }

    private final Source source;
    private final LongSupplier clock;
    private final Sleeper sleeper;
    private final long p;
    private final Deque<Reading> pending = new ArrayDeque<>();
    private long due;
    private boolean started;
    private boolean interrupted;

    /**
     * @param source  the source to poll
     * @param periodS period in seconds, {@code > 0}; raised to the source's minimum interval
     */
    public Poller(Source source, double periodS) {
        this(source, periodS, Ticks::ticksMs, Thread::sleep);
    }

    /**
     * @param source  the source to poll
     * @param periodS period in seconds, {@code > 0}; raised to the source's minimum interval
     * @param clock   returns ms in the domain of {@link Ticks#ticksMs()}
     * @param sleeper blocks for a number of ms
     */
    public Poller(Source source, double periodS, LongSupplier clock, Sleeper sleeper) {
        p = periodMs(periodS, source.minInterval());
        this.source = source;
        this.clock = Objects.requireNonNull(clock, "clock");
        this.sleeper = Objects.requireNonNull(sleeper, "sleeper");
    }

    /**
     * The period in ms used by {@code Poller} and {@code Scheduler}.
     *
     * @param periodS      requested period in seconds, {@code > 0} and finite
     * @param minIntervalS the source's minimum interval in seconds
     * @return {@code max(1, ceil(x − 0.001))} with {@code x = 1000·max(periodS, minIntervalS)}
     */
    public static long periodMs(double periodS, double minIntervalS) {
        if (!(periodS > 0) || !Double.isFinite(periodS)) throw new IllegalArgumentException("periodS must be > 0");
        // The absolute 0.001 ms keeps binary rounding from adding a whole millisecond.
        return Math.max(1L, (long) Math.ceil(1000 * Math.max(periodS, minIntervalS) - 0.001));
    }

    @Override
    public Iterator<Reading> iterator() {
        return this;
    }

    /** Waits for the next slot if no reading is pending, and acquires it. */
    @Override
    public boolean hasNext() {
        if (pending.isEmpty() && !interrupted) {
            try {
                if (Thread.currentThread().isInterrupted()) throw new InterruptedException();
                awaitSlot();
                pending.addAll(source.readAll());
            } catch (InterruptedException e) {
                interrupted = true;
                Thread.currentThread().interrupt();
            }
        }
        return !pending.isEmpty();
    }

    @Override
    public Reading next() {
        if (!hasNext()) throw new NoSuchElementException("the polling thread was interrupted");
        return pending.removeFirst();
    }

    private void awaitSlot() throws InterruptedException {
        if (!started) {
            started = true;
            due = clock.getAsLong();
            return;
        }
        due = Ticks.ticksAdd(due, p);
        long late = Ticks.ticksDiff(clock.getAsLong(), due);
        if (late < 0) sleeper.sleep(-late);
        else if (late >= p) due = Ticks.ticksAdd(due, (late / p) * p);
    }
}
