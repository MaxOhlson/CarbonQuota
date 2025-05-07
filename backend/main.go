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

	if err := game.InitGame() ; err != nil {
	    fmt.Println("Error initializing game:", err)
	    return
	}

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


// StartTickLoop körs i bakgrunden och triggar
// 1) tick på spelet
// 2) status‐push
// 3) migration då och då
func StartTickLoop() {
    ticker := time.NewTicker(3 * time.Second)
    defer ticker.Stop()

    nextMigration := randomMigrationInterval()
    currentTick := 0

    for range ticker.C {
        // 1) Kör ett tick, få ut vilka som behöver status‐uppdatering
        usernames := game.Manager.Tick()

        // 2) Skicka status till alla aktiva spelare
        sendAllStatuses(usernames)

        // 3) Kanske migration?
        currentTick++
        if currentTick >= nextMigration {
            currentTick = 0
            nextMigration = randomMigrationInterval()
            handleMigration()
        }

		/// Annan logik ... 
    }
}

// randomMigrationInterval ger ett slumpmässigt värde [20..50]
func randomMigrationInterval() int {
    return 5
}

// sendAllStatuses skickar statusInfo till en lista användare
func sendAllStatuses(usernames []string) {
    for _, u := range usernames {
        websocket.SendPrivateStatus(u)
    }
}

// handleMigration anropar World.Migration och vidarebefordrar nya medborgare
func handleMigration() {

	// Migration returns:
	// success,
	// [honor1Usernames], diff1,
	// [honor2Usernames], diff2,
	// [honor4Usernames], diff4,
	// [honor5Usernames], diff5
    success,
    h1, d1,
    h2, d2,
    h4, d4,
    h5, d5 := game.Manager.World.Migration()

    if !success {
        return
    }

    // Skicka bara till de grupper som faktiskt fått ny befolkning
  
    sendNewCitizensGroup(h1, d1, false)
    sendNewCitizensGroup(h2, d2, false)
    sendNewCitizensGroup(h4, d4, true)
    sendNewCitizensGroup(h5, d5, true)
}

// sendNewCitizensGroup gör null‐check och anropar websocket.SendNewCitizens
func sendNewCitizensGroup(usernames []string, diff int, incomming bool) {
    if len(usernames) == 0 {
        return
    }
    websocket.SendNewCitizens(usernames, diff, incomming)
}
