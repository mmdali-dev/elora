package middleware

import (
	"testing"
	"time"
)

func TestLimiterAllowAndRefill(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewLimiter(2)
	l.now = func() time.Time { return now }

	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("first request rejected")
	}
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("second request rejected")
	}
	ok, wait := l.Allow("a")
	if ok {
		t.Fatal("third request accepted")
	}
	if wait <= 0 {
		t.Fatalf("wait = %v", wait)
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("independent key rejected")
	}

	now = now.Add(30 * time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("refilled request rejected")
	}
}

func TestLimiterStaleBucketCleanup(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewLimiter(10)
	l.now = func() time.Time { return now }
	for i := 0; i < 10001; i++ {
		l.Allow(string(rune(i)))
	}
	now = now.Add(11 * time.Minute)
	l.Allow("fresh")
	l.mu.Lock()
	size := len(l.buckets)
	l.mu.Unlock()
	if size != 1 {
		t.Fatalf("stale buckets not cleaned: %d", size)
	}
}
