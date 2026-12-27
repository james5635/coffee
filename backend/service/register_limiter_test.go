package service

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func reserveRegFailures(l *registerLimiter, email, source string, n int) {
	for i := 0; i < n; i++ {
		if _, ok := l.Reserve(email, source); !ok {
			return
		}
	}
}

func TestRegisterLimiterBlocksByEmailAndSource(t *testing.T) {
	limiter := newRegisterLimiter()
	limiter.now = func() time.Time { return time.Unix(1000, 0) }
	limiter.window = 15 * time.Minute
	email, source := "alice@example.com", "203.0.113.10"

	for i := 0; i < maxRegAccountSourceFailures; i++ {
		if _, ok := limiter.Reserve(email, source); !ok {
			t.Fatalf("attempt %d: blocked too early", i+1)
		}
	}
	if _, ok := limiter.Reserve(email, source); ok {
		t.Fatalf("expected email+source throttle after %d attempts", maxRegAccountSourceFailures)
	}
	// Same email from a different source is still allowed (different pair bucket).
	if _, ok := limiter.Reserve(email, "198.51.100.20"); !ok {
		t.Fatal("different source should not share the email+source bucket")
	}
	// Different email from the same source is still allowed.
	if _, ok := limiter.Reserve("bob@example.com", source); !ok {
		t.Fatal("different email should not share the email+source bucket")
	}
}

func TestRegisterLimiterRecoversAfterWindow(t *testing.T) {
	limiter := newRegisterLimiter()
	now := time.Unix(1000, 0)
	limiter.now = func() time.Time { return now }
	limiter.window = 15 * time.Minute

	reserveRegFailures(limiter, "alice@example.com", "203.0.113.10", maxRegAccountSourceFailures)
	now = now.Add(15 * time.Minute)
	if _, ok := limiter.Reserve("alice@example.com", "203.0.113.10"); !ok {
		t.Fatal("expected throttle to expire after the window")
	}
}

func TestRegisterLimiterSuccessClearsEmailSourceBucket(t *testing.T) {
	limiter := newRegisterLimiter()
	email, source := "alice@example.com", "203.0.113.10"
	var at time.Time
	for i := 0; i < maxRegAccountSourceFailures-1; i++ {
		var ok bool
		at, ok = limiter.Reserve(email, source)
		if !ok {
			t.Fatalf("reserve %d failed", i)
		}
	}
	// The failures stay in the wider buckets; a success clears the pair bucket.
	limiter.RecordSuccess(email, source, at)
	if _, ok := limiter.Reserve(email, source); !ok {
		t.Fatal("success should clear the email+source failure count")
	}
}

func TestRegisterLimiterSuccessLeavesNoEmptyBuckets(t *testing.T) {
	limiter := newRegisterLimiter()
	at, ok := limiter.Reserve("alice@example.com", "203.0.113.10")
	if !ok {
		t.Fatal("Reserve failed")
	}
	limiter.RecordSuccess("alice@example.com", "203.0.113.10", at)
	if len(limiter.failures) != 0 {
		t.Fatalf("empty buckets retained after success: %v", limiter.failures)
	}
}

func TestRegisterLimiterReleaseOnInfrastructureError(t *testing.T) {
	limiter := newRegisterLimiter()
	email, source := "alice@example.com", "203.0.113.10"
	for i := 0; i < maxRegAccountSourceFailures; i++ {
		at, ok := limiter.Reserve(email, source)
		if !ok {
			t.Fatalf("reserve %d failed", i)
		}
		limiter.Release(email, source, at)
	}
	if _, ok := limiter.Reserve(email, source); !ok {
		t.Fatal("released attempts should not count toward the limit")
	}
}

func TestRegisterLimiterSourceAndEmailWideLimits(t *testing.T) {
	limiter := newRegisterLimiter()
	source := "203.0.113.10"
	for i := 0; i < maxRegSourceFailures; i++ {
		email := string(rune('a'+i%26)) + string(rune('0'+i/26)) + "@example.com"
		if _, ok := limiter.Reserve(email, source); !ok {
			t.Fatalf("source-wide limit blocked at %d distinct emails", i)
		}
	}
	if _, ok := limiter.Reserve("other@example.com", source); ok {
		t.Fatal("expected source-wide throttle after 30 attempts")
	}
	// A different source is not affected by the source-wide throttle.
	if _, ok := limiter.Reserve("other@example.com", "198.51.100.20"); !ok {
		t.Fatal("different source should not be affected by source-wide throttle")
	}

	limiter2 := newRegisterLimiter()
	for i := 0; i < maxRegAccountFailures; i++ {
		source := fmt.Sprintf("203.0.113.%d", i+1)
		if _, ok := limiter2.Reserve("alice@example.com", source); !ok {
			t.Fatalf("email-wide limit blocked at %d distinct sources", i)
		}
	}
	if _, ok := limiter2.Reserve("alice@example.com", "203.0.113.99"); ok {
		t.Fatal("expected email-wide throttle after 10 attempts")
	}
}

func TestRegisterLimiterReservesConcurrentAttemptsAtomically(t *testing.T) {
	limiter := newRegisterLimiter()
	email, source := "alice@example.com", "203.0.113.10"
	var wg sync.WaitGroup
	var mu sync.Mutex
	admitted := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := limiter.Reserve(email, source); ok {
				mu.Lock()
				admitted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if admitted != maxRegAccountSourceFailures {
		t.Fatalf("admitted %d concurrent attempts, want %d", admitted, maxRegAccountSourceFailures)
	}
}
