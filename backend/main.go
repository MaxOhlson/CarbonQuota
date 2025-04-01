package main

import (
	"fmt"
	"net/http"

	"CarbonQuest/handlers"
	"CarbonQuest/middleware"

	"CarbonQuest/database"
)

type User struct {
	Name string `json:"name"`
}

func main() {
	database.InitDatabase()

	http.HandleFunc("/", middleware.WithCORS(handlers.HomeHandler))
	http.HandleFunc("/api/name", middleware.WithCORS(handlers.NameHandler))
	http.HandleFunc("/api/login", middleware.WithCORS(handlers.LoginHandler))
	http.HandleFunc("/api/register", middleware.WithCORS(handlers.RegisterHandler))
	http.HandleFunc("/local-ip", middleware.WithCORS(handlers.LocalIPHandler))
	http.HandleFunc("/health", middleware.WithCORS(handlers.HealthHandler))

	http.HandleFunc("/ws", handlers.WebsocketHandler)

	fmt.Println("Servern körs på http://localhost:8080")
	http.ListenAndServe("0.0.0.0:8080", nil)
}
