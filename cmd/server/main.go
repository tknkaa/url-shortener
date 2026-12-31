package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"shortener/internal/handler"
	"shortener/internal/store"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	warmupTime, err := time.ParseDuration(os.Getenv("WARMUP"))
	if err != nil {
		warmupTime = 20 * time.Second
	}
	host, _ := os.Hostname()
	s, kind := store.New()
	fmt.Println("store:", kind, "warmup:", warmupTime)

	http.ListenAndServe(":"+port, handler.New(s, host, warmupTime))
}
