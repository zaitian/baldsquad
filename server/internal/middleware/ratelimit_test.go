package middleware

import (
	"testing"
	"time"
)

func TestLoginGuardBlocksAfterMaxFailures(t *testing.T) {
	guard := NewLoginGuard(3, time.Minute)
	now := time.Now()
	key := "127.0.0.1|alice"

	for i := 0; i < 3; i++ {
		if blocked, _ := guard.Blocked(key, now); blocked {
			t.Fatalf("should not be blocked before reaching max failures (attempt %d)", i+1)
		}
		guard.RecordFailure(key, now)
	}
	blocked, wait := guard.Blocked(key, now)
	if !blocked || wait <= 0 {
		t.Fatalf("expected blocked with positive wait, got blocked=%v wait=%v", blocked, wait)
	}
	if blocked, _ := guard.Blocked(key, now.Add(2*time.Minute)); blocked {
		t.Fatalf("expected lock to expire after duration")
	}
}

func TestLoginGuardReset(t *testing.T) {
	guard := NewLoginGuard(2, time.Minute)
	now := time.Now()
	guard.RecordFailure("k", now)
	guard.Reset("k")
	guard.RecordFailure("k", now)
	if blocked, _ := guard.Blocked("k", now); blocked {
		t.Fatalf("reset should clear previous failures")
	}
}
