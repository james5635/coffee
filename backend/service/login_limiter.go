package service

import (
	"errors"
	"sync"
	"time"
)

// ErrLoginThrottled is returned when a login attempt exceeds the throttling
// policy. It is distinct from ErrUnauthenticated so clients can tell a
// temporary lockout from bad credentials.
var ErrLoginThrottled = errors.New("auth: too many login attempts")

const (
	loginThrottleWindow          = 15 * time.Minute
	maxAccountSourceFailures     = 5
	maxAccountFailures           = 15
	maxSourceFailures            = 30
	maxLoginLimiterEntries       = 10000
	loginAccountSourceKeyPrefix  = "as\x00"
	loginAccountKeyPrefix        = "a\x00"
	loginSourceKeyPrefix         = "s\x00"
)

// loginLimiter throttles failed logins using a sliding window across three
// buckets: (account, source IP), account (across sources) and source IP
// (across accounts). It is safe for concurrent requests and bounded in size.
type loginLimiter struct {
	mu         sync.Mutex
	now        func() time.Time
	window     time.Duration
	failures   map[string][]time.Time
	maxEntries int
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{
		now:        time.Now,
		window:     loginThrottleWindow,
		failures:   make(map[string][]time.Time),
		maxEntries: maxLoginLimiterEntries,
	}
}

// Allowed reports whether a login attempt may proceed without exceeding any
// bucket. Throttled attempts are not recorded, so lockouts expire on time.
func (l *loginLimiter) Allowed(account, source string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := l.now().Add(-l.window)
	keys := loginFailureKeys(account, source)
	limits := [3]int{maxAccountSourceFailures, maxAccountFailures, maxSourceFailures}
	for i, key := range keys {
		times := pruneLoginTimes(l.failures[key], cutoff)
		l.failures[key] = times
		if len(times) >= limits[i] {
			return false
		}
	}
	return true
}

// RecordFailure adds a failed attempt to all three buckets.
func (l *loginLimiter) RecordFailure(account, source string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)
	for _, key := range loginFailureKeys(account, source) {
		l.failures[key] = append(pruneLoginTimes(l.failures[key], cutoff), now)
	}
	l.pruneExpired(cutoff)
}

// RecordSuccess clears the (account, source) bucket; wider buckets are kept so
// successes cannot be used to wash out IP-wide or account-wide abuse.
func (l *loginLimiter) RecordSuccess(account, source string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, loginAccountSourceKey(account, source))
}

func (l *loginLimiter) pruneExpired(cutoff time.Time) {
	for key, times := range l.failures {
		times = pruneLoginTimes(times, cutoff)
		if len(times) == 0 {
			delete(l.failures, key)
		} else {
			l.failures[key] = times
		}
	}
	if len(l.failures) <= l.maxEntries {
		return
	}
	// Evict the keys whose most recent failure is oldest until bounded again.
	for len(l.failures) > l.maxEntries {
		var oldestKey string
		var oldestTime time.Time
		for key, times := range l.failures {
			last := times[len(times)-1]
			if oldestKey == "" || last.Before(oldestTime) {
				oldestKey, oldestTime = key, last
			}
		}
		delete(l.failures, oldestKey)
	}
}

func loginFailureKeys(account, source string) [3]string {
	return [3]string{
		loginAccountSourceKey(account, source),
		loginAccountKeyPrefix + account,
		loginSourceKeyPrefix + source,
	}
}

func loginAccountSourceKey(account, source string) string {
	return loginAccountSourceKeyPrefix + account + "\x00" + source
}

func pruneLoginTimes(times []time.Time, cutoff time.Time) []time.Time {
	keep := 0
	for _, at := range times {
		if at.After(cutoff) {
			times[keep] = at
			keep++
		}
	}
	return times[:keep]
}
