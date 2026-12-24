package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	// Storage -> Service -> Transport
	mux := http.NewServeMux()

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server is running...")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start", "error", err)
	}
}
