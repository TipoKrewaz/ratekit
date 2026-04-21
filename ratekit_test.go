package ratekit

import (
	"sync"
	"testing"
	"time"
)

func TestBucketCapacity(t *testing.T) {
	b := NewTokenBucket(3, 1)
	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("req %d should pass", i+1)
		}
	}
	if b.Allow() {
		t.Fatal("4th request must be denied")
	}
}

func TestBucketRefill(t *testing.T) {
	b := NewTokenBucket(1, 1)
	// инжектим таймер — не спим в тестах
	base := time.Now()
	cur := base
	b.now = func() time.Time { return cur }
	// resync internal state with injected clock
	b.last = cur

	if !b.Allow() {
		t.Fatal("first should pass")
	}
	if b.Allow() {
		t.Fatal("second should be denied")
	}

	cur = base.Add(1100 * time.Millisecond) // +1.1s -> refill чуть больше 1 токена
	if !b.Allow() {
		t.Fatal("should allow after 1.1s")
	}
}

func TestBucketAllowN(t *testing.T) {
	b := NewTokenBucket(5, 0)
	if !b.AllowN(3) {
		t.Fatal("allow 3 must pass")
	}
	if b.AllowN(3) {
		t.Fatal("allow 3 again must be denied (only 2 left)")
	}
	if !b.AllowN(2) {
		t.Fatal("allow 2 must pass (exactly 2 left)")
	}
	if b.AllowN(0) != true {
		t.Fatal("allow 0 should always be true")
	}
}

func TestBucketConcurrent(t *testing.T) {
	b := NewTokenBucket(100, 0) // рефилла нет — чистый старт с 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	passed := 0

	for i := 0; i < 300; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if b.Allow() {
				mu.Lock()
				passed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if passed != 100 {
		t.Fatalf("expected exactly 100 passes, got %d", passed)
	}
}

func TestWindowLimit(t *testing.T) {
	w := NewSlidingWindow(3, time.Second)
	base := time.Now()
	cur := base
	w.now = func() time.Time { return cur }

	for i := 0; i < 3; i++ {
		if !w.Allow() {
			t.Fatalf("req %d should pass", i+1)
		}
	}
	if w.Allow() {
		t.Fatal("4th must be denied within window")
	}
}

func TestWindowSlide(t *testing.T) {
	w := NewSlidingWindow(2, 100*time.Millisecond)
	base := time.Now()
	cur := base
	w.now = func() time.Time { return cur }

	w.Allow()
	w.Allow()
	if w.Allow() {
		t.Fatal("3rd within window must be denied")
	}

	cur = base.Add(150 * time.Millisecond)
	if !w.Allow() {
		t.Fatal("should allow after window slide")
	}
	if w.Used() == 0 {
		t.Fatal("used should be >0 right after allow")
	}
}

func TestWindowConcurrent(t *testing.T) {
	w := NewSlidingWindow(50, time.Hour)
	var wg sync.WaitGroup
	var mu sync.Mutex
	passed := 0

	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if w.Allow() {
				mu.Lock()
				passed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if passed != 50 {
		t.Fatalf("expected exactly 50 passes, got %d", passed)
	}
}
