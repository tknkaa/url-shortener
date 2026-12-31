package handler

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"shortener/internal/store"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<title>shortener</title>
<form method="post" action="/shorten">
  <input name="url" type="url" placeholder="https://example.com" required size="40">
  <input name="code" placeholder="custom code (optional)" size="20">
  <button>Shorten</button>
</form>
{{if .}}<p><a href="{{.}}">{{.}}</a></p>{{end}}
`))

func newCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func New(s store.Store, host string, warmupTime time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
		url := r.FormValue("url")
		if url == "" {
			http.Error(w, "url is required", http.StatusBadRequest)
			return
		}
		code := r.FormValue("code")
		if code == "" {
			code = newCode()
		} else if _, taken, err := s.Find(r.Context(), code); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		} else if taken {
			http.Error(w, "code already taken", http.StatusConflict)
			return
		}
		if err := s.Save(r.Context(), code, url); err != nil {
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
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page.Execute(w, "")
	})
	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		url, ok, err := s.Find(r.Context(), r.PathValue("code"))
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
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	f := &freezer{}
	mux.HandleFunc("POST /freeze", f.freeze)
	return f.wrap(startWarmup(warmupTime).wrap(mux))
}
