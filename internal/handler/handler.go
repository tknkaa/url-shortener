package handler

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"shortener/internal/store"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<title>shortener</title>
<form method="post" action="/shorten">
  <input name="url" type="url" placeholder="https://example.com" required size="40">
  <button>Shorten</button>
</form>
{{if .}}<p><a href="{{.}}">{{.}}</a></p>{{end}}
`))

func newCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func Register(s store.Store, host string) {
	http.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
		url := r.FormValue("url")
		if url == "" {
			http.Error(w, "url is required", http.StatusBadRequest)
			return
		}
		code := newCode()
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
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page.Execute(w, "")
	})
	http.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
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
}
