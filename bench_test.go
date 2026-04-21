package ratekit

import (
	"testing"
	"time"
)

func BenchmarkBucketAllow(b *testing.B) {
	tb := NewTokenBucket(1_000_000, 1_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tb.Allow()
	}
}

func BenchmarkBucketAllowParallel(b *testing.B) {
	tb := NewTokenBucket(1_000_000, 1_000_000)
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tb.Allow()
		}
	})
}

func BenchmarkWindowAllow(b *testing.B) {
	w := NewSlidingWindow(1_000_000, time.Hour)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Allow()
	}
}
