package handler

import (
	"net/http"
	"sync/atomic"
	"time"
)

type warmup struct {
	done atomic.Bool
}

func startWarmup(d time.Duration) *warmup {
	w := &warmup{}
	time.AfterFunc(d, func() { w.done.Store(true) })
	return w
}

func (w *warmup) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if !w.done.Load() {
			http.Error(rw, "warming up", http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(rw, r)
	})
}
