package main

import (
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/TipoKrewaz/ratekit"
)

// per-IP ограничение: 10 запросов за 10 секунд. Храним по одной sliding-window
// на айпишник. Чтобы карта не росла бесконечно — раз в минуту выкидываем
// тех кто не заходил и не имеет активных timestamp'ов в окне.
type ipLimiter struct {
	mu      sync.Mutex
	buckets map[string]*ratekit.SlidingWindow
}

func newIPLimiter() *ipLimiter {
	l := &ipLimiter{buckets: make(map[string]*ratekit.SlidingWindow)}
	go l.gcLoop()
	return l
}

func (l *ipLimiter) get(ip string) *ratekit.SlidingWindow {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b, ok := l.buckets[ip]; ok {
		return b
	}
	b := ratekit.NewSlidingWindow(10, 10*time.Second)
	l.buckets[ip] = b
	return b
}

func (l *ipLimiter) gcLoop() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for range t.C {
		l.mu.Lock()
		for ip, w := range l.buckets {
			if w.Used() == 0 {
				delete(l.buckets, ip)
			}
		}
		l.mu.Unlock()
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (l *ipLimiter) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !l.get(ip).Allow() {
			w.Header().Set("Retry-After", "10")
			http.Error(w, "slow down", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	lim := newIPLimiter()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hi\n"))
	})

	log.Println("listening on :8080 (limit: 10 req / 10s per ip)")
	if err := http.ListenAndServe(":8080", lim.wrap(mux)); err != nil {
		log.Fatal(err)
	}
}
