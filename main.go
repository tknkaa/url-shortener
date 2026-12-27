package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/redis/go-redis/v9"
)

type store interface {
	save(ctx context.Context, code, url string) error
	find(ctx context.Context, code string) (string, bool, error)
}

type memoryStore struct {
	mu    sync.RWMutex
	links map[string]string
}

func (s *memoryStore) save(_ context.Context, code, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links[code] = url
	return nil
}

func (s *memoryStore) find(_ context.Context, code string) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.links[code]
	return url, ok, nil
}

type redisStore struct {
	client *redis.Client
}

func (s *redisStore) save(ctx context.Context, code, url string) error {
	return s.client.Set(ctx, code, url, 0).Err()
}

func (s *redisStore) find(ctx context.Context, code string) (string, bool, error) {
	url, err := s.client.Get(ctx, code).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	return url, err == nil, err
}

func newCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func newStore() (store, string) {
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		return &redisStore{client: redis.NewClient(&redis.Options{Addr: addr})}, "redis " + addr
	}
	return &memoryStore{links: map[string]string{}}, "memory"
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<title>shortener</title>
<form method="post" action="/shorten">
  <input name="url" type="url" placeholder="https://example.com" required size="40">
  <button>Shorten</button>
</form>
{{if .}}<p><a href="{{.}}">{{.}}</a></p>{{end}}
`))

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	host, _ := os.Hostname()
	s, kind := newStore()
	fmt.Println("store:", kind)

	http.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
		url := r.FormValue("url")
		if url == "" {
			http.Error(w, "url is required", http.StatusBadRequest)
			return
		}
		code := newCode()
		if err := s.save(r.Context(), code, url); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		short := "http://" + r.Host + "/" + code
		if strings.Contains(r.Header.Get("Accept"), "text/html") {
			page.Execute(w, short)
			return
		}
		fmt.Fprintf(w, "%s (saved by %s)\n", short, host)
	})
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page.Execute(w, "")
	})
	http.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		url, ok, err := s.find(r.Context(), r.PathValue("code"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !ok {
			http.Error(w, "not found on "+host, http.StatusNotFound)
			return
		}
		http.Redirect(w, r, url, http.StatusFound)
	})
	http.ListenAndServe(":"+port, nil)
}
