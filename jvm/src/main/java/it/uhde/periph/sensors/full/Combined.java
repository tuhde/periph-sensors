package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.ScalarSource;
import it.uhde.periph.sensors.Ticks;
import java.util.List;

/** Base of the sources computed from several others. */
abstract class Combined implements ScalarSource {
    final List<ScalarSource> sources;

    Combined(List<? extends ScalarSource> sources) {
        this.sources = List.copyOf(sources);
        if (this.sources.isEmpty()) throw new IllegalArgumentException("at least one source is required");
    }

    /** Reads the sources one after another: they often share a bus. */
    final Reading[] readSources() {
        Reading[] readings = new Reading[sources.size()];
        for (int i = 0; i < readings.length; i++) readings[i] = sources.get(i).read();
        return readings;
    }

    static long oldest(Reading[] readings) {
        long t = readings[0].tMs();
        for (Reading r : readings) {
            if (Ticks.ticksDiff(r.tMs(), t) < 0) t = r.tMs();
        }
        return t;
    }

    @Override
    public void trigger() {
        sources.forEach(ScalarSource::trigger);
    }

    @Override
    public boolean isReady() {
        return sources.stream().allMatch(ScalarSource::isReady);
    }

    /** @return the slowest input's interval: once it has passed, every input measures again */
    @Override
    public double minInterval() {
        return sources.stream().mapToDouble(ScalarSource::minInterval).max().orElse(0);
    }

    @Override
    public void close() {
        sources.forEach(ScalarSource::close);
    }
}
