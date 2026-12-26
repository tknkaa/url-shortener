package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"sync"
)

type store struct {
	mu    sync.RWMutex
	links map[string]string
}

func (s *store) save(url string) string {
	b := make([]byte, 4)
	rand.Read(b)
	code := base64.RawURLEncoding.EncodeToString(b)
	s.mu.Lock()
	s.links[code] = url
	s.mu.Unlock()
	return code
}

func (s *store) find(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.links[code]
	return url, ok
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	host, _ := os.Hostname()
	s := &store{links: map[string]string{}}

	http.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
		url := r.FormValue("url")
		if url == "" {
			http.Error(w, "url is required", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "%s (saved by %s)\n", s.save(url), host)
	})
	http.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		url, ok := s.find(r.PathValue("code"))
		if !ok {
			http.Error(w, "not found on "+host, http.StatusNotFound)
			return
		}
		http.Redirect(w, r, url, http.StatusFound)
	})
	http.ListenAndServe(":"+port, nil)
}
