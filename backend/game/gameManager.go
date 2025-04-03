package game

import (
	"fmt"
	"sync"
	"time"

	"CarbonQuest/database"
	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/models"
)

// TODO: tänka på var mutex låsen borde vara så att dem verkligen bara låser dem nödvändiga delarna

type GameManager struct {
	World    *models.World
	mu       sync.Mutex
	Ticker   *time.Ticker
	Database *database.GormDatabase
}

var Manager *GameManager

func InitGame() {
	Manager = &GameManager{
		World:    models.NewWorld(),
		Ticker:   time.NewTicker(3 * time.Second),
		Database: DBsetup.GetDBInstance(),
	}

	go func() {
		for range Manager.Ticker.C {
			Manager.Tick()
		}
	}()
}

func (g *GameManager) LoginPlayer(username string) *models.City {
	g.mu.Lock()
	defer g.mu.Unlock()
	city, err := g.World.LoadCityIntoWorld(g.Database, username)
	fmt.Println(city)
	if city == nil || err != nil {
		// city didnt exist
		fmt.Println("city didnt exist")
		city = g.World.AddCity(username)
	}

	return city
}

func (g *GameManager) LogoutPlayer(username string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.World.SaveUserCity(g.Database, username)

	// NOTE: nu uppdateras den inte om client är offline? det kanske vi vill
	g.World.RemoveCity(username)
}

func (g *GameManager) Tick() []string {
	g.mu.Lock()
	defer g.mu.Unlock()

	fmt.Printf("Tick körs - %d städer, miljö: %d\n", len(g.World.Cities), g.World.Environment.Amount)
	g.World.Tick()

	usernames := []string{}
	for _, city := range g.World.Cities {
		if city != nil {
			usernames = append(usernames, city.Username)
		}
	}

	return usernames
}

func (g *GameManager) GetStatus(username string) models.Status {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.World.GetStatus(username)
}
