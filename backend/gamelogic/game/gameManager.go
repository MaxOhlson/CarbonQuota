package game

import (
	"fmt"

	"CarbonQuest/database"
	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/models"
)

// TODO: tänka på var mutex låsen borde vara så att dem verkligen bara låser dem nödvändiga delarna

// A Game manager is a struct that maintains metadata about a currently running game
type GameManager struct {
	World    *models.World
	Database *database.GormDatabase
}

var Manager *GameManager

// Initializes the game manager and starts the ticker
func InitGame() error {
	db := DBsetup.GetDBInstance()
	world, err := models.LoadWorld(db)
	if world == nil && err != nil {
		fmt.Println("World could not be loaded, creating a new one")
		world = models.NewWorld()
	} else {
		fmt.Println("World loaded successfully: ", world)
	}
	Manager = &GameManager{
		World:    world,
		Database: db,
	}
	return nil
}

// Logs in a player, if they have a city a pointer to that city is returned, otherwise
// a new city is allocated to them and a poinnter to it is returned
func (g *GameManager) LoginPlayer(username string) *models.City {
	fmt.Println("Login player: ", username)
	city, err := g.World.LoadCityIntoWorld(g.Database, username)

	if city == nil || err != nil {
		fmt.Println("city didnt exist: ", username)
		city = g.World.AddCity(username)
	}

	return city
}

// Saves the city to the database and removes it from the world
func (g *GameManager) LogoutPlayer(username string) {
	g.World.SaveUserCity(g.Database, username)

	// NOTE: nu uppdateras den inte om client är offline? det kanske vi vill
	g.World.RemoveCity(username)
}

// Ticks the world, returns all logged in usernames
func (g *GameManager) Tick() []string {
	// fmt.Printf("Tick körs - %d städer, miljö: %d\n", len(g.World.Cities), g.World.Environment.Amount)
	g.World.Tick()
	if err := g.World.Save(g.Database); err != nil {
		fmt.Println("Error saving world:", err)
	}

	usernames := []string{}
	for _, city := range g.World.Cities {
		if city != nil {
			usernames = append(usernames, city.Username)
		}
	}

	return usernames
}

// Returns the users status
func (g *GameManager) GetStatus(db *database.GormDatabase, username string) models.Status {
	return g.World.GetStatus(db, username)
}

func (g *GameManager) BuyMarketItem(buyer string, seller string, marketItemId int) error {
	wasLoggedOut := false
	sellerCity := g.World.GetCity(seller)
	if sellerCity == nil {
		// read in seller city, make the sell and then save and remove the city again
		wasLoggedOut = true
		sellerCity, _ = g.World.LoadCityIntoWorld(g.Database, seller)
	}
	buyerCity := g.World.GetCity(buyer)
	err := g.World.SellMarketItem(marketItemId, buyerCity, sellerCity)

	// Give and Take honor from cities
	sellerHonor := sellerCity.Honor.HonorValue
	buyerHonor := buyerCity.Honor.HonorValue

	diff := (sellerHonor - buyerHonor) / 2
	// if negative diff, buyer is better
	// if positive diff, seller is better

	buyerCity.Honor.HonorValue += diff
	sellerCity.Honor.HonorValue -= diff

	if wasLoggedOut {
		g.World.SaveUserCity(g.Database, seller)
		g.World.RemoveCity(seller)
	}

	return err
}

func (g *GameManager) RemoveMarketItem(marketItemId int) error {
	return g.World.RemoveMarketItem(marketItemId)
}
