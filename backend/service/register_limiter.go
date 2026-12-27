package service

import (
	"errors"
	"time"
)

var (
	// ErrRegisterThrottled is returned when a self-registration attempt exceeds
	// the throttling policy. It is distinct from ErrInvalidInput and
	// ErrConflict so clients can tell a temporary lockout from a bad payload or
	// a taken email.
	ErrRegisterThrottled = errors.New("auth: too many registration attempts")
)

const (
	registerThrottleWindow      = 15 * time.Minute
	maxRegAccountSourceFailures = 3
	maxRegAccountFailures       = 10
	maxRegSourceFailures        = 30
	maxRegisterLimiterEntries   = 10000

	regAccountSourceKeyPrefix = "AS\x00"
	regAccountKeyPrefix       = "A\x00"
	regSourceKeyPrefix        = "S\x00"
)

// registerLimiter throttles self-registration attempts using a sliding window
// across three buckets: (email, source IP), email (across sources) and source
// IP (across emails). Each attempt is reserved before the password is hashed or
// a user row is written, so a signup flood cannot burn CPU on Argon2id or fill
// the user table. It is safe for concurrent requests and bounded in size.
//
// The embedded slidingWindowLimiter promotes Reserve, Release, RecordSuccess
// and the now/window/failure fields, which tests use to drive time and limits
// directly (mirroring loginLimiter).
type registerLimiter struct {
	*slidingWindowLimiter
}

func newRegisterLimiter() *registerLimiter {
	return &registerLimiter{
		slidingWindowLimiter: newSlidingWindowLimiter(
			registerThrottleWindow,
			[3]int{maxRegAccountSourceFailures, maxRegAccountFailures, maxRegSourceFailures},
			regFailureKeys,
			maxRegisterLimiterEntries,
		),
	}
}

func regFailureKeys(account, source string) [3]string {
	return [3]string{
		regAccountSourceKey(account, source),
		regAccountKey(account),
		regSourceKey(source),
	}
}

func regAccountSourceKey(account, source string) string {
	return regAccountSourceKeyPrefix + account + "\x00" + source
}

func regAccountKey(account string) string {
	return regAccountKeyPrefix + account
}

func regSourceKey(source string) string {
	return regSourceKeyPrefix + source
}
