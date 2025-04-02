package game

import (
	"fmt"
	"sync"
	"time"

	"CarbonQuest/database"
	"CarbonQuest/models"
)

type GameManager struct {
	World    *models.World
	mu       sync.Mutex
	Ticker   *time.Ticker
	Database *database.GormDatabase
}

var Manager *GameManager

func InitGame(db *database.GormDatabase) {
	Manager = &GameManager{
		World:    models.NewWorld(),
		Ticker:   time.NewTicker(3 * time.Second),
		Database: db,
		// TODO: mutex??
	}

	go func() {
		for range Manager.Ticker.C {
			Manager.Tick()
		}
	}()
}

func (g *GameManager) AddPlayer(username string) *models.City {
	g.mu.Lock()
	defer g.mu.Unlock()
	city, err := g.World.LoadCityIntoWorld(g.Database, username)
	if err != nil {
		// city didnt exist
		fmt.Println("city didnt exist")
		city = g.World.AddCity(username)
	}

	return city
}

// TODO: en save city funktion

func (g *GameManager) Tick() {
	g.mu.Lock()
	defer g.mu.Unlock()
	fmt.Printf("Tick körs - %d städer, miljö: %d\n", len(g.World.Cities), g.World.Environment.Amount)
	// TODO: Här måste jag göra något som kan uppdatera alla klienter, med deras privata information, men också den globala som ska broadcastas
	g.World.Tick()
}

func (g *GameManager) GetStatus(username string) models.Status {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.World.GetStatus(username)
}
