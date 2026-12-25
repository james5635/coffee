package service

import (
	"sync"
	"testing"
	"time"
)

func reserveFailures(l *loginLimiter, account, source string, n int) {
	for i := 0; i < n; i++ {
		if _, ok := l.Reserve(account, source); !ok {
			return
		}
	}
}

func TestLoginLimiterBlocksByAccountAndSource(t *testing.T) {
	limiter := newLoginLimiter()
	limiter.now = func() time.Time { return time.Unix(1000, 0) }
	limiter.window = 15 * time.Minute
	account, source := "alice@example.com", "203.0.113.10"

	for i := 0; i < 5; i++ {
		if _, ok := limiter.Reserve(account, source); !ok {
			t.Fatalf("attempt %d: blocked too early", i+1)
		}
	}
	if _, ok := limiter.Reserve(account, source); ok {
		t.Fatal("expected account+source throttle after 5 attempts")
	}
	// Same account from a different source is still allowed.
	if _, ok := limiter.Reserve(account, "198.51.100.20"); !ok {
		t.Fatal("different source should not share the account+source bucket")
	}
	// Different account from the same source is still allowed.
	if _, ok := limiter.Reserve("bob@example.com", source); !ok {
		t.Fatal("different account should not share the account+source bucket")
	}
}

func TestLoginLimiterRecoversAfterWindow(t *testing.T) {
	limiter := newLoginLimiter()
	now := time.Unix(1000, 0)
	limiter.now = func() time.Time { return now }
	limiter.window = 15 * time.Minute

	reserveFailures(limiter, "alice@example.com", "203.0.113.10", 5)
	now = now.Add(15 * time.Minute)
	if _, ok := limiter.Reserve("alice@example.com", "203.0.113.10"); !ok {
		t.Fatal("expected throttle to expire after the window")
	}
}

func TestLoginLimiterSuccessClearsAccountSourceBucket(t *testing.T) {
	limiter := newLoginLimiter()
	account, source := "alice@example.com", "203.0.113.10"
	var at time.Time
	for i := 0; i < 4; i++ {
		var ok bool
		at, ok = limiter.Reserve(account, source)
		if !ok {
			t.Fatalf("reserve %d failed", i)
		}
	}
	// The 4 failures stay in the wider buckets; a success clears the pair bucket.
	limiter.RecordSuccess(account, source, at)
	if _, ok := limiter.Reserve(account, source); !ok {
		t.Fatal("success should clear the account+source failure count")
	}
}

func TestLoginLimiterSuccessLeavesNoEmptyBuckets(t *testing.T) {
	limiter := newLoginLimiter()
	at, ok := limiter.Reserve("alice@example.com", "203.0.113.10")
	if !ok {
		t.Fatal("Reserve failed")
	}
	limiter.RecordSuccess("alice@example.com", "203.0.113.10", at)
	if len(limiter.failures) != 0 {
		t.Fatalf("empty buckets retained after success: %v", limiter.failures)
	}
}

func TestLoginLimiterReleaseOnInfrastructureError(t *testing.T) {
	limiter := newLoginLimiter()
	account, source := "alice@example.com", "203.0.113.10"
	for i := 0; i < 5; i++ {
		at, ok := limiter.Reserve(account, source)
		if !ok {
			t.Fatalf("reserve %d failed", i)
		}
		limiter.Release(account, source, at)
	}
	if _, ok := limiter.Reserve(account, source); !ok {
		t.Fatal("released attempts should not count toward the limit")
	}
}

func TestLoginLimiterSourceAndAccountWideLimits(t *testing.T) {
	limiter := newLoginLimiter()
	source := "203.0.113.10"
	for i := 0; i < 30; i++ {
		account := string(rune('a'+i%26)) + string(rune('0'+i/26)) + "@example.com"
		if _, ok := limiter.Reserve(account, source); !ok {
			t.Fatalf("source-wide limit blocked at %d distinct accounts", i)
		}
	}
	if _, ok := limiter.Reserve("other@example.com", source); ok {
		t.Fatal("expected source-wide throttle after 30 attempts")
	}
	if _, ok := limiter.Reserve("other@example.com", "198.51.100.20"); !ok {
		t.Fatal("different source should not be affected by source-wide throttle")
	}
}

func TestLoginLimiterReservesConcurrentAttemptsAtomically(t *testing.T) {
	limiter := newLoginLimiter()
	account, source := "alice@example.com", "203.0.113.10"
	var wg sync.WaitGroup
	var mu sync.Mutex
	admitted := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := limiter.Reserve(account, source); ok {
				mu.Lock()
				admitted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if admitted != maxAccountSourceFailures {
		t.Fatalf("admitted %d concurrent attempts, want %d", admitted, maxAccountSourceFailures)
	}
}
