package seatlayer

import (
	"context"
	"math/rand"
	"net/http"
	"net/http/httptrace"
	"sync/atomic"
	"time"
)

// When a call goes out again, and how long it waits first. Kept apart from the
// transport so the rules can be read in one place. Every SeatLayer server SDK
// follows the same ones.

// repeat says what sending a call again can do.
type repeat int

const (
	// repeatOnce could happen twice, so it is sent again only when the API
	// certainly did not act on it.
	repeatOnce repeat = iota
	// repeatRead changes nothing.
	repeatRead
	// repeatReplay is answered by the API with the first answer, because it knows
	// the Idempotency-Key.
	repeatReplay
	// repeatSafe names what it did in the request itself: a booking reference, a
	// hold's own key, the hold to release.
	repeatSafe
)

const (
	// The wait before the second try. It doubles with every further try.
	firstWait      = 500 * time.Millisecond
	longestBackoff = 8 * time.Second
	// A rate limit that names no wait.
	rateLimitWait = time.Second

	// The longest Retry-After the client sleeps through on its own. A rate-limit
	// window rolls over within a minute. A longer wait goes back to the caller as
	// the error, which carries the number, instead of blocking a request handler
	// for it.
	maxRateLimitWait   = time.Minute
	maxUnavailableWait = 10 * time.Second

	// The first try of a read gets this long, then a second one goes out with the
	// full time limit. A server that is just starting can keep one request waiting
	// for many seconds while it answers the next one at once.
	firstReadTimeout = 5 * time.Second
	// A try with less time than this left is not worth starting.
	shortestTry = time.Second
)

// isRetryable reports whether a status is worth another try.
//
// 429 and 5xx are transient by definition. A 4xx is the API saying the request
// itself is wrong; retrying only burns rate-limit budget and delays the error
// the caller needs to see.
func isRetryable(status int) bool {
	return status == http.StatusTooManyRequests ||
		status == http.StatusRequestTimeout ||
		(status >= 500 && status < 600)
}

// withJitter makes a wait up to a quarter longer, at most a second, so clients
// that failed at the same moment do not come back at the same moment.
func withJitter(wait time.Duration) time.Duration {
	return wait + time.Duration(rand.Float64()*float64(min(wait/4, time.Second)))
}

func backoff(failures int) time.Duration {
	return min(longestBackoff, firstWait<<min(failures-1, 10))
}

// failureWait is the wait after this many tries that got no usable answer.
func failureWait(failures int) time.Duration { return withJitter(backoff(failures)) }

// answerWait is the wait after an answer that may be tried again. It reports
// false when the API asked for more than the client waits. A negative
// retryAfter, in seconds, means the API did not say.
func answerWait(status, failures int, retryAfter float64) (time.Duration, bool) {
	own, longest := backoff(failures), maxUnavailableWait
	if status == http.StatusTooManyRequests {
		longest = maxRateLimitWait
		if retryAfter < 0 {
			own = max(own, rateLimitWait)
		}
	}
	if retryAfter > longest.Seconds() {
		return 0, false
	}
	return withJitter(max(own, time.Duration(retryAfter*float64(time.Second)))), true
}

// connectionTrace knows whether a request got as far as a connection. Without
// one, no byte of it can have reached the API.
type connectionTrace struct{ asked, got atomic.Bool }

func (t *connectionTrace) context(ctx context.Context) context.Context {
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GetConn: func(string) { t.asked.Store(true) },
		GotConn: func(httptrace.GotConnInfo) { t.got.Store(true) },
	})
}

// neverSent is true only when the request certainly never went out. A custom
// http.RoundTripper that does not report its connections is not that.
func (t *connectionTrace) neverSent() bool { return t.asked.Load() && !t.got.Load() }

// sleepCtx waits, but gives up immediately if the caller cancels.
func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return &ConnectionError{Op: "waiting to retry", Err: ctx.Err()}
	}
}
