package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Poller;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.Source;
import it.uhde.periph.sensors.Ticks;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;
import java.util.function.Consumer;
import java.util.function.LongSupplier;

/** Polls several sources, each at its own drift-free period, on the calling thread. */
public final class Scheduler {
    private static final class Entry {
        final Source source;
        final Consumer<? super Reading> callback;
        final long p;
        long due;
        boolean started;

        Entry(Source source, Consumer<? super Reading> callback, long p) {
            this.source = source;
            this.callback = callback;
            this.p = p;
        }
    }

    private final LongSupplier clock;
    private final Poller.Sleeper sleeper;
    private final List<Entry> entries = new ArrayList<>();

    /** A scheduler on the system clock. */
    public Scheduler() {
        this(Ticks::ticksMs, Thread::sleep);
    }

    /**
     * @param clock   returns ms in the domain of {@link Ticks#ticksMs()}
     * @param sleeper used by {@link #run()} between acquisitions
     */
    public Scheduler(LongSupplier clock, Poller.Sleeper sleeper) {
        this.clock = Objects.requireNonNull(clock, "clock");
        this.sleeper = Objects.requireNonNull(sleeper, "sleeper");
    }

    /**
     * Adds a source. Every reading it delivers is passed to {@code callback}, once per period.
     *
     * @param source   the source
     * @param periodS  period in seconds, {@code > 0}; raised to the source's minimum interval
     * @param callback receives the readings
     */
    public void add(Source source, double periodS, Consumer<? super Reading> callback) {
        entries.add(new Entry(source, Objects.requireNonNull(callback, "callback"),
                Poller.periodMs(periodS, source.minInterval())));
    }

    /**
     * Acquires every source that is due.
     *
     * @return seconds until the next acquisition is due
     */
    public double runOnce() {
        if (entries.isEmpty()) throw new IllegalStateException("no sources added");
        for (Entry e : entries) {
            long now = clock.getAsLong();
            if (!e.started) {
                e.started = true;
                e.due = now;
            }
            long late = Ticks.ticksDiff(now, e.due);
            if (late < 0) continue;
            e.due = Ticks.ticksAdd(e.due, (late / e.p + 1) * e.p);
            e.source.readAll().forEach(e.callback);
        }
        long now = clock.getAsLong();
        long wait = Long.MAX_VALUE;
        for (Entry e : entries) wait = Math.min(wait, Ticks.ticksDiff(e.due, now));
        return Math.max(0, wait) / 1000.0;
    }

    /** Runs until the calling thread is interrupted, sleeping between acquisitions. */
    public void run() {
        while (!Thread.currentThread().isInterrupted()) {
            long ms = Math.round(runOnce() * 1000);
            if (ms == 0) continue;
            try {
                sleeper.sleep(ms);
            } catch (InterruptedException ex) {
                Thread.currentThread().interrupt();
            }
        }
    }
}
