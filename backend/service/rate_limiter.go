package service

import (
	"sync"
	"time"
)

// slidingWindowLimiter is a generic sliding-window request throttle keyed by
// three buckets: (account, source), account-wide, and source-wide. Each
// attempt is reserved atomically with the limit check so concurrent bursts
// cannot exceed the cap before the underlying work runs.
//
// Keys are namespaced by the caller via keyFunc so login and registration can
// share the same algorithm without colliding buckets. It is safe for concurrent
// use and bounded in size.
type slidingWindowLimiter struct {
	mu         sync.Mutex
	now        func() time.Time
	window     time.Duration
	failures   map[string][]time.Time
	limits     [3]int
	keyFunc    func(account, source string) [3]string
	maxEntries int
}

func newSlidingWindowLimiter(window time.Duration, limits [3]int,
	keyFunc func(account, source string) [3]string, maxEntries int) *slidingWindowLimiter {
	return &slidingWindowLimiter{
		now:        time.Now,
		window:     window,
		failures:   make(map[string][]time.Time),
		limits:     limits,
		keyFunc:    keyFunc,
		maxEntries: maxEntries,
	}
}

// Reserve atomically checks every bucket and reserves one attempt in all three.
// The returned timestamp identifies the reservation for a later Release or
// RecordSuccess. A reserved attempt counts toward the limit even while its
// underlying work is still in flight.
func (l *slidingWindowLimiter) Reserve(account, source string) (time.Time, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)
	keys := l.keyFunc(account, source)
	for i, key := range keys {
		if len(pruneWindow(l.failures[key], cutoff)) >= l.limits[i] {
			l.pruneExpired(cutoff)
			return time.Time{}, false
		}
	}
	for _, key := range keys {
		l.failures[key] = append(pruneWindow(l.failures[key], cutoff), now)
	}
	l.pruneExpired(cutoff)
	return now, true
}

// Release removes a reservation after an infrastructure failure, so temporary
// errors do not consume the caller's quota. Prior failures are preserved.
func (l *slidingWindowLimiter) Release(account, source string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range l.keyFunc(account, source) {
		l.setTimes(key, removeWindowTime(l.failures[key], at))
	}
	l.pruneExpired(l.now().Add(-l.window))
}

// RecordSuccess clears the (account, source) bucket and removes the successful
// attempt's reservation from the wider account and source buckets.
func (l *slidingWindowLimiter) RecordSuccess(account, source string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := l.keyFunc(account, source)
	delete(l.failures, keys[0])    // (account, source) bucket
	for _, key := range keys[1:] { // account and source buckets
		l.setTimes(key, removeWindowTime(l.failures[key], at))
	}
	l.pruneExpired(l.now().Add(-l.window))
}

func (l *slidingWindowLimiter) setTimes(key string, times []time.Time) {
	if len(times) == 0 {
		delete(l.failures, key)
		return
	}
	l.failures[key] = times
}

func (l *slidingWindowLimiter) pruneExpired(cutoff time.Time) {
	for key, times := range l.failures {
		times = pruneWindow(times, cutoff)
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

func pruneWindow(times []time.Time, cutoff time.Time) []time.Time {
	keep := 0
	for _, at := range times {
		if at.After(cutoff) {
			times[keep] = at
			keep++
		}
	}
	return times[:keep]
}

func removeWindowTime(times []time.Time, at time.Time) []time.Time {
	for i, t := range times {
		if t.Equal(at) {
			return append(times[:i], times[i+1:]...)
		}
	}
	return times
}
