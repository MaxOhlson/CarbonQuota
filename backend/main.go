package main

import (
	"fmt"
	"net/http"

	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/handlers"
	"CarbonQuest/middleware"
)

type User struct {
	Name string `json:"name"`
}

func main() {
	//Important need to fire up main in migration/migration.go first
	db := DBsetup.GetDBInstance()

	http.HandleFunc("/", middleware.WithCORS(handlers.HomeHandler))
	http.HandleFunc("/api/name", middleware.WithCORS(handlers.NameHandler))
	http.HandleFunc("/api/login", middleware.WithCORS(handlers.LoginHandler(db)))
	http.HandleFunc("/api/register", middleware.WithCORS(handlers.RegisterHandler(db)))
	http.HandleFunc("/local-ip", middleware.WithCORS(handlers.LocalIPHandler))
	http.HandleFunc("/health", middleware.WithCORS(handlers.HealthHandler))

	http.HandleFunc("/ws", handlers.WebsocketHandler)

	fmt.Println("Servern körs på http://localhost:8080")
	http.ListenAndServe("0.0.0.0:8080", nil)
}


