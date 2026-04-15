package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"dont-miss-passwd/internal/handler"
)

func main() {
	pepper := strings.TrimSpace(os.Getenv("APP_MASTER_PEPPER"))
	if pepper == "" {
		log.Println("APP_MASTER_PEPPER is empty: deterministic mode will be unavailable")
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.Handle("/", handler.NewWebHandler(pepper))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Server is running on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
