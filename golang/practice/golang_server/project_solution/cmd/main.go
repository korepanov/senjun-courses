package main

import (
	"log"
	"net/http"
	"time"

	"server.com/internal/router"
	"server.com/internal/tools"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", router.Index)
	mux.HandleFunc("POST /play", router.Play)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      tools.Logging(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Println("RPS запущен на http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
