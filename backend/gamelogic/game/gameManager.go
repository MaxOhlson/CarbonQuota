package game

import (
	"fmt"
	"sync"
	"time"

	"CarbonQuest/database"
	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/models"
)

// TODO: tänka på var mutex låsen borde vara så att dem verkligen bara låser dem nödvändiga delarna

// A Game manager is a struct that maintains metadata about a currently running game
type GameManager struct {
	World    *models.World
	mu       sync.Mutex
	Ticker   *time.Ticker
	Database *database.GormDatabase
}

var Manager *GameManager

// Initializes the game manager and starts the ticker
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

// Logs in a player, if they have a city a pointer to that city is returned, otherwise 
// a new city is allocated to them and a poinnter to it is returned
func (g *GameManager) LoginPlayer(username string) *models.City {
	g.mu.Lock()
	defer g.mu.Unlock()
	city, err := g.World.LoadCityIntoWorld(g.Database, username)
	fmt.Println(city)
	if city == nil || err != nil {
		fmt.Println("city didnt exist")
		city = g.World.AddCity(username)
	}

	return city
}

// Saves the city to the database and removes it from the world
func (g *GameManager) LogoutPlayer(username string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.World.SaveUserCity(g.Database, username)

	// NOTE: nu uppdateras den inte om client är offline? det kanske vi vill
	g.World.RemoveCity(username)
}

// Ticks the world, returns all logged in usernames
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

// Returns the users status
func (g *GameManager) GetStatus(username string) models.Status {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.World.GetStatus(username)
}
