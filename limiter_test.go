package limiter

import (
	"testing"
	"time"
)

func TestBucketAllowAndRefill(t *testing.T) {
	t0 := time.Unix(1000, 0)
	b := NewBucket(2, 1, t0)

	if !b.Allow(1, t0) {
		t.Fatal("expected first request to pass")
	}
	if !b.Allow(1, t0) {
		t.Fatal("expected second request to pass")
	}
	if b.Allow(1, t0) {
		t.Fatal("expected third request at same instant to be rate-limited")
	}
	if !b.Allow(1, t0.Add(time.Second)) {
		t.Fatal("expected token refill after 1 second")
	}
}
