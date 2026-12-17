package it.uhde.periph.sensors.full;

import it.uhde.periph.sensors.Channel;
import it.uhde.periph.sensors.Quantity;
import it.uhde.periph.sensors.Reading;
import it.uhde.periph.sensors.Sensor;
import java.util.List;

/** Vector and image channels of a {@link Sensor}. Scalar channels come from {@link Sensor#channel}. */
public final class Channels {
    private Channels() {}

    /**
     * @param sensor   the sensor
     * @param quantity a vector quantity
     * @return a source for its primary channel
     * @throws IllegalArgumentException if the sensor does not provide it as a vector
     */
    public static Vector3Source vector(Sensor sensor, Quantity quantity) {
        return vector(sensor, quantity, "");
    }

    /**
     * @param sensor   the sensor
     * @param quantity a vector quantity
     * @param name     the channel name
     * @return a source for that value
     * @throws IllegalArgumentException if the sensor does not provide the pair as a vector
     */
    public static Vector3Source vector(Sensor sensor, Quantity quantity, String name) {
        if (!quantity.isVector()) throw new IllegalArgumentException(quantity + " is not a vector quantity");
        int index = indexOf(sensor, quantity, name);
        class View extends Delegate implements Vector3Source {
            View() {
                super(sensor, index);
            }
        }
        return new View();
    }

    /**
     * @param sensor   a sensor that implements {@link Imaging}
     * @param quantity the quantity of the image
     * @param name     the channel name of the image
     * @return a source for the image
     * @throws IllegalArgumentException if the sensor does not provide an image
     */
    public static ImageSource image(Sensor sensor, Quantity quantity, String name) {
        if (!(sensor instanceof Imaging size)) throw new IllegalArgumentException("sensor does not deliver an image");
        int index = indexOf(sensor, quantity, name);
        class View extends Delegate implements ImageSource {
            View() {
                super(sensor, index);
            }

            @Override public int width() { return size.width(); }
            @Override public int height() { return size.height(); }
        }
        return new View();
    }

    private static int indexOf(Sensor sensor, Quantity quantity, String name) {
        int index = sensor.quantities().indexOf(new Channel(quantity, name));
        if (index < 0) throw new IllegalArgumentException("sensor does not provide " + quantity + " '" + name + "'");
        return index;
    }

    private abstract static class Delegate {
        private final Sensor sensor;
        private final int index;

        Delegate(Sensor sensor, int index) {
            this.sensor = sensor;
            this.index = index;
        }

        public List<Channel> quantities() { return List.of(sensor.quantities().get(index)); }
        public Reading read() { return sensor.read().get(index); }
        public List<Reading> readAll() { return List.of(read()); }
        public void trigger() { sensor.trigger(); }
        public boolean isReady() { return sensor.isReady(); }
        public double minInterval() { return sensor.minInterval(); }
        public void close() { sensor.close(); }
    }
}
