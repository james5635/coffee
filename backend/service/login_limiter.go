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
	loginThrottleWindow         = 15 * time.Minute
	maxAccountSourceFailures    = 5
	maxAccountFailures          = 15
	maxSourceFailures           = 30
	maxLoginLimiterEntries      = 10000
	loginAccountSourceKeyPrefix = "as\x00"
	loginAccountKeyPrefix       = "a\x00"
	loginSourceKeyPrefix        = "s\x00"
)

// loginLimiter throttles failed logins using a sliding window across three
// buckets: (account, source IP), account (across sources) and source IP
// (across accounts). Each attempt is reserved atomically with the limit check
// so concurrent bursts cannot exceed the cap before failures are recorded.
// It is safe for concurrent requests and bounded in size.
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

// Reserve atomically checks every bucket and reserves one attempt in all three.
// The returned timestamp identifies the reservation for a later Release or
// RecordSuccess. A reserved attempt counts toward the limit even while its
// credential verification is still in flight.
func (l *loginLimiter) Reserve(account, source string) (time.Time, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)
	keys := loginFailureKeys(account, source)
	limits := [3]int{maxAccountSourceFailures, maxAccountFailures, maxSourceFailures}
	for i, key := range keys {
		if len(pruneLoginTimes(l.failures[key], cutoff)) >= limits[i] {
			l.pruneExpired(cutoff)
			return time.Time{}, false
		}
	}
	for _, key := range keys {
		l.failures[key] = append(pruneLoginTimes(l.failures[key], cutoff), now)
	}
	l.pruneExpired(cutoff)
	return now, true
}

// Release removes a reservation after an infrastructure failure, so temporary
// errors do not consume the caller's quota. Prior failures are preserved.
func (l *loginLimiter) Release(account, source string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range loginFailureKeys(account, source) {
		l.setTimes(key, removeLoginTime(l.failures[key], at))
	}
	l.pruneExpired(l.now().Add(-l.window))
}

// RecordSuccess clears the (account, source) bucket and removes the successful
// attempt's reservation from the wider account and source buckets.
func (l *loginLimiter) RecordSuccess(account, source string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, loginAccountSourceKey(account, source))
	for _, key := range []string{loginAccountKey(account), loginSourceKey(source)} {
		l.setTimes(key, removeLoginTime(l.failures[key], at))
	}
	l.pruneExpired(l.now().Add(-l.window))
}

func (l *loginLimiter) setTimes(key string, times []time.Time) {
	if len(times) == 0 {
		delete(l.failures, key)
		return
	}
	l.failures[key] = times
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
		loginAccountKey(account),
		loginSourceKey(source),
	}
}

func loginAccountSourceKey(account, source string) string {
	return loginAccountSourceKeyPrefix + account + "\x00" + source
}

func loginAccountKey(account string) string {
	return loginAccountKeyPrefix + account
}

func loginSourceKey(source string) string {
	return loginSourceKeyPrefix + source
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

func removeLoginTime(times []time.Time, at time.Time) []time.Time {
	for i, t := range times {
		if t.Equal(at) {
			return append(times[:i], times[i+1:]...)
		}
	}
	return times
}
