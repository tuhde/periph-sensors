package sensors

import "errors"

// ErrorCode is the uniform reason a reading has quality Error.
type ErrorCode uint8

// The error codes. NoError is the zero value of readings that carry a value.
const (
	NoError ErrorCode = iota
	NotReady
	Timeout
	Bus
	Range
	NotSupported
)

// String returns the name of the code as written in the specification.
func (c ErrorCode) String() string {
	switch c {
	case NoError:
		return "NONE"
	case NotReady:
		return "NOT_READY"
	case Timeout:
		return "TIMEOUT"
	case Bus:
		return "BUS"
	case Range:
		return "RANGE"
	case NotSupported:
		return "NOT_SUPPORTED"
	}
	return "UNKNOWN"
}

// Error makes an ErrorCode usable as an error. A driver wrapper or a custom sensor can
// return a code to choose it directly; FromError gives it back unchanged.
func (c ErrorCode) Error() string { return "periph-sensors: " + c.String() }

// FromError maps an error returned by a driver's read method to an ErrorCode: nil is
// NoError; an ErrorCode in the chain is itself; deadline errors and errors whose
// Timeout method returns true are Timeout; errors.ErrUnsupported is NotSupported;
// everything else is Bus.
func FromError(err error) ErrorCode {
	if err == nil {
		return NoError
	}
	// Walked by hand: errors.As needs reflection, which is large on microcontrollers.
	// os.ErrDeadlineExceeded and context.DeadlineExceeded both have a Timeout method.
	for e := err; e != nil; {
		if code, ok := e.(ErrorCode); ok {
			return code
		}
		if t, ok := e.(interface{ Timeout() bool }); ok && t.Timeout() {
			return Timeout
		}
		if e == errors.ErrUnsupported {
			return NotSupported
		}
		u, ok := e.(interface{ Unwrap() error })
		if !ok {
			break
		}
		e = u.Unwrap()
	}
	return Bus
}

// IsStale reports whether the age of r at nowMs exceeds staleAfterS seconds.
func IsStale(r Reading, nowMs int64, staleAfterS float64) bool {
	return float64(TicksDiff(nowMs, r.TMs)) > staleAfterS*1000
}
