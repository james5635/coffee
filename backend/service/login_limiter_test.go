package service

import (
	"sync"
	"testing"
	"time"
)

func TestLoginLimiterBlocksByAccountAndSource(t *testing.T) {
	limiter := newLoginLimiter()
	limiter.now = func() time.Time { return time.Unix(1000, 0) }
	limiter.window = 15 * time.Minute
	account, source := "alice@example.com", "203.0.113.10"

	for i := 0; i < 5; i++ {
		if !limiter.Allowed(account, source) {
			t.Fatalf("attempt %d: blocked too early", i+1)
		}
		limiter.RecordFailure(account, source)
	}
	if limiter.Allowed(account, source) {
		t.Fatal("expected account+source throttle after 5 failures")
	}
	// Same account from a different source is still allowed.
	if !limiter.Allowed(account, "198.51.100.20") {
		t.Fatal("different source should not share the account+source bucket")
	}
	// Different account from the same source is still allowed.
	if !limiter.Allowed("bob@example.com", source) {
		t.Fatal("different account should not share the account+source bucket")
	}
}

func TestLoginLimiterRecoversAfterWindow(t *testing.T) {
	limiter := newLoginLimiter()
	now := time.Unix(1000, 0)
	limiter.now = func() time.Time { return now }
	limiter.window = 15 * time.Minute

	for i := 0; i < 5; i++ {
		limiter.RecordFailure("alice@example.com", "203.0.113.10")
	}
	now = now.Add(15 * time.Minute)
	if !limiter.Allowed("alice@example.com", "203.0.113.10") {
		t.Fatal("expected throttle to expire after the window")
	}
}

func TestLoginLimiterSuccessClearsAccountSourceBucket(t *testing.T) {
	limiter := newLoginLimiter()
	account, source := "alice@example.com", "203.0.113.10"
	for i := 0; i < 4; i++ {
		limiter.RecordFailure(account, source)
	}
	limiter.RecordSuccess(account, source)
	limiter.RecordFailure(account, source)
	if !limiter.Allowed(account, source) {
		t.Fatal("success should clear the account+source failure count")
	}
}

func TestLoginLimiterSourceAndAccountWideLimits(t *testing.T) {
	limiter := newLoginLimiter()
	source := "203.0.113.10"
	for i := 0; i < 30; i++ {
		account := string(rune('a'+i%26)) + string(rune('0'+i/26)) + "@example.com"
		if !limiter.Allowed(account, source) {
			t.Fatalf("source-wide limit blocked at %d distinct accounts", i)
		}
		limiter.RecordFailure(account, source)
	}
	if limiter.Allowed("other@example.com", source) {
		t.Fatal("expected source-wide throttle after 30 failures")
	}
	if !limiter.Allowed("other@example.com", "198.51.100.20") {
		t.Fatal("different source should not be affected by source-wide throttle")
	}
}

func TestLoginLimiterIsConcurrencySafe(t *testing.T) {
	limiter := newLoginLimiter()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limiter.Allowed("alice@example.com", "203.0.113.10")
			limiter.RecordFailure("alice@example.com", "203.0.113.10")
		}()
	}
	wg.Wait()
	if limiter.Allowed("alice@example.com", "203.0.113.10") {
		t.Fatal("expected throttle after concurrent failures")
	}
}
