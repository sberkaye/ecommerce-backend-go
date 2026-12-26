package main

import (
	"log"
	"net/http"
	"time"

	"github.com/sberkaye/ecommerce-backend-go/internal/order"
	"github.com/sberkaye/ecommerce-backend-go/internal/user"
)

func main() {
	// Storage -> Service -> Transport
	userRepo := user.NewMemoryRepository()
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	orderRepo := order.NewMemoryRepository()
	orderService := order.NewService(orderRepo)
	orderHandler := order.NewHandler(orderService)

	mux := http.NewServeMux()

	userHandler.RegisterRoutes(mux)
	orderHandler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server is running...")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start", "error", err)
	}
}
