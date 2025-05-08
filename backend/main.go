package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/events"
	"CarbonQuest/gamelogic/game"
	"CarbonQuest/handlers"
	"CarbonQuest/handlers/websocket"
	"CarbonQuest/middleware"
)

type User struct {
	Name string `json:"name"`
}

// Global variables
var LocalEvents []events.Event
var GlobalEvents []events.Event

func main() {
	// open the database and set it to db
	db := DBsetup.InitDatabase()
	DBsetup.SetupMigrations(db)

	/// Fill upp events
	LocalEvents = fillUpLocalEvents()
	GlobalEvents = fillUpGlobalEvents()

	if err := game.InitGame(); err != nil {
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

	// Events locals
	numberOfLocalEvents := len(LocalEvents)
	numberOfGlobalEvents := len(GlobalEvents)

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

		/// Events ///

		// step 1 |  Handle Local events
        // Loop through cities,
		for _, city := range game.Manager.World.Cities {
			if city == nil {
				continue
			}
			// randomly select an event
			randomEventIndex := rand.Intn(numberOfLocalEvents)
            
			// get the local event
			randomEvent := LocalEvents[randomEventIndex]

			// get local event odds
			eventOdds := events.GetOddsLocal(randomEvent, city)

			// Test the event, should it happen?
			if events.RollDice(eventOdds) {
                events.ApplyEventLocal(randomEvent, city)
                //ONLY notify here, else it did not happen
                msg := events.GetEventString(randomEvent);
                // TODO: redo event chat msg so that it takes, sender string
                websocket.SendEventChatMessage(msg, city.Username)
            }
		}
		
        // Step 2 | handle global events
        // get the global event to test
        randomEventIndexGlobal := rand.Intn(numberOfGlobalEvents)
        // get odds for event
        randomEventGlobal := GlobalEvents[randomEventIndexGlobal]
        eventOddsGlobal := events.GetOddsGlobal(randomEventGlobal, game.Manager.World)
		 
        if (events.RollDice(eventOddsGlobal)){
            events.ApplyEventGlobal(randomEventGlobal, game.Manager.World)
            //Notify everyone
            msg := events.GetEventString(randomEventGlobal)
            // Shows as Global event in chat
            sender := "Global Event"
            websocket.SendEventChatMessage(msg, sender)
        }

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

// // =========== Event Stuffsone =============
func fillUpLocalEvents() []events.Event {
	return []events.Event{events.NewMineralVein()}
}

func fillUpGlobalEvents() []events.Event {
	return []events.Event{events.NewPandemic()}
}
