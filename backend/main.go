package main

import (
	"fmt"
	"net/http"
	"time"

	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/game"
	"CarbonQuest/handlers"
	"CarbonQuest/handlers/websocket"
	"CarbonQuest/middleware"
)

type User struct {
	Name string `json:"name"`
}

func main() {
	// open the database and set it to db
	db := DBsetup.InitDatabase()
	DBsetup.SetupMigrations(db)

	game.InitGame()

	go StartTickLoop()

	http.HandleFunc("/", middleware.WithCORS(handlers.DefaultHandler))
	http.HandleFunc("/api/name", middleware.WithCORS(handlers.NameHandler))
	http.HandleFunc("/api/login", middleware.WithCORS(handlers.LoginHandler())) // se förklaring varför dessa ser annorlunda i respektive fil
	http.HandleFunc("/api/register", middleware.WithCORS(handlers.RegisterHandler()))
	http.HandleFunc("/local-ip", middleware.WithCORS(handlers.LocalIPHandler))
	http.HandleFunc("/health", middleware.WithCORS(handlers.HealthHandler))

	http.HandleFunc("/ws", websocket.WebsocketHandler)

	fmt.Println("Servern körs på http://localhost:8080")
	http.ListenAndServe("0.0.0.0:8080", nil)
}

// Starts a goroutine that ticks every 3 seconds and sends the status to each client
func StartTickLoop() {
	ticker := time.NewTicker(3 * time.Second)
	for range ticker.C {
		usernames := game.Manager.Tick()
		for _, username := range usernames {
			websocket.SendPrivateStatus(username)
		}
	}
}
