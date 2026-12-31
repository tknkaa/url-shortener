package main

import (
	"fmt"
	"net/http"
	"os"

	"shortener/internal/handler"
	"shortener/internal/store"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	host, _ := os.Hostname()
	s, kind := store.New()
	fmt.Println("store:", kind)

	handler.Register(s, host)
	http.ListenAndServe(":"+port, nil)
}
