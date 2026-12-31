package handler

import (
	"net/http"
	"sync/atomic"
)

type freezer struct {
	frozen atomic.Bool
}

func (f *freezer) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.frozen.Load() {
			<-r.Context().Done()
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (f *freezer) freeze(w http.ResponseWriter, r *http.Request) {
	f.frozen.Store(true)
	w.Write([]byte("frozen\n"))
}
