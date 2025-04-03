package main

import (
	"fmt"
	"net/http"
	"time"

	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/game"
	"CarbonQuest/handlers"
	"CarbonQuest/middleware"
)

type User struct {
	Name string `json:"name"`
}

func main() {
	// open the database and set it to db
	db := DBsetup.InitDatabase(false)
	DBsetup.SetupMigrations(db)

	game.InitGame(db)

	StartTickLoop()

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

func StartTickLoop() {
	ticker := time.NewTicker(3 * time.Second)
	go func() {
		for range ticker.C {
			usernames := game.Manager.Tick()
			for _, username := range usernames {
				handlers.SendPrivateStatus(username)
			}
		}
	}()
}
