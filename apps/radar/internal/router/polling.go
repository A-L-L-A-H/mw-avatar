package router

import "time"

// Poll backoff bounds. Delays are bounded so a long outage never pushes the next attempt
// beyond maxPollDelay, and jitter keeps multiple routers from polling in lockstep.
const (
	pollJitterFraction = 0.10
	maxPollDelay       = 10 * time.Minute
	maxBackoffShift    = 3 // base, 2x, 4x, 8x
)

// NextPollDelay returns the delay before the next poll of one router.
//
// failures is the number of consecutive failed attempts before this one (0 after success).
// randFloat is in [0,1) and is injected so tests are deterministic; callers pass rand.Float64().
func NextPollDelay(base time.Duration, failures int, randFloat float64) time.Duration {
	if base <= 0 {
		base = 60 * time.Second
	}
	delay := base
	if failures > 0 {
		shift := failures
		if shift > maxBackoffShift {
			shift = maxBackoffShift
		}
		delay = base << shift
	}
	capDelay := maxPollDelay
	if base > capDelay {
		// Never slow a deliberately slow router below its configured interval.
		capDelay = base
	}
	if delay > capDelay {
		delay = capDelay
	}

	// Jitter in [1-fraction, 1+fraction).
	factor := 1 - pollJitterFraction + 2*pollJitterFraction*randFloat
	jittered := time.Duration(float64(delay) * factor)
	if jittered > capDelay {
		return capDelay
	}
	return jittered
}
