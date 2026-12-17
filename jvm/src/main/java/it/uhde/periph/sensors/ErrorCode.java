package it.uhde.periph.sensors;

import java.io.IOException;
import java.net.SocketTimeoutException;
import java.util.concurrent.TimeoutException;
import java.util.regex.Pattern;

/** Uniform error codes of {@link Quality#ERROR} readings. */
public enum ErrorCode {
    /** No valid value yet. */
    NOT_READY,
    /** The device did not answer in time. */
    TIMEOUT,
    /** Transfer or data integrity failure. */
    BUS,
    /** Value outside the measurable range. */
    RANGE,
    /** The operation does not exist on this device. */
    NOT_SUPPORTED;

    // periph drivers report timeouts as IOExceptions that differ only in their message.
    private static final Pattern TIMEOUT_MESSAGE =
            Pattern.compile("timeout|timed out|\\bwithin \\d+ ?m?s\\b", Pattern.CASE_INSENSITIVE);

    /**
     * Maps an exception thrown by a driver's read method to an error code. An
     * {@link IOException} whose message reports a timeout counts as {@link #TIMEOUT}.
     *
     * @param e the exception
     * @return the matching code
     */
    public static ErrorCode of(Throwable e) {
        if (e instanceof TimeoutException || e instanceof SocketTimeoutException) return TIMEOUT;
        if (e instanceof IOException && e.getMessage() != null
                && TIMEOUT_MESSAGE.matcher(e.getMessage()).find()) return TIMEOUT;
        if (e instanceof UnsupportedOperationException) return NOT_SUPPORTED;
        return BUS;
    }
}
