package ratekit

import (
	"sync"
	"time"
)

// SlidingWindow — sliding-log. Держит до limit таймстемпов в кольцевом буфере,
// всё старше window отбрасывается на следующем Allow.
//
// Память O(limit) на объект. Для большого числа ключей — см. Redis ZSET.
type SlidingWindow struct {
	mu     sync.Mutex
	window time.Duration
	limit  int
	stamps []time.Time
	head   int
	size   int
	now    func() time.Time
}

func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	if limit <= 0 {
		limit = 1
	}
	return &SlidingWindow{
		window: window,
		limit:  limit,
		stamps: make([]time.Time, limit),
		now:    time.Now,
	}
}

func (s *SlidingWindow) Allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	t := s.now()
	cut := t.Add(-s.window)

	for s.size > 0 {
		idx := s.oldest()
		if s.stamps[idx].Before(cut) {
			s.size--
		} else {
			break
		}
	}

	if s.size >= s.limit {
		return false
	}

	s.stamps[s.head] = t
	s.head = (s.head + 1) % s.limit
	s.size++
	return true
}

func (s *SlidingWindow) Used() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.size
}

func (s *SlidingWindow) oldest() int {
	i := s.head - s.size
	if i < 0 {
		i += s.limit
	}
	return i
}
