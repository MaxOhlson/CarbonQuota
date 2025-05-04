package models

import (
	"fmt"
	"slices"
	"sort"
	"sync"

	"CarbonQuest/database"
)

// TODO: någonting för att spara alla marketitems, alternativt en funktion som hämtar alla marketitems när man loggar in
type World struct {
	Cities      []*City
	Environment Resource
	mu          sync.RWMutex
}

// A status is owned buildings, not owned buildings, private and global resources, the purpose is that it
// has all the data that needs to show in the front end, and is sent to the front end every tick
type Status struct {
	OwnedBuildings    []JsonBuilding    `json:"ownedBuildings"`
	NotOwnedBuildings []string          `json:"notOwnedBuildings"`
	PrivateResources  map[string]int    `json:"privateResources"`
	GlobalResources   map[string]int    `json:"globalResources"`
	Leaderboard       []LeaderboardUser `json:"leaderboard"`
}

// Send a sorted list of users and their scores
type LeaderboardUser struct {
	Username string `json:"username"`
	Score    int    `json:"score"`
}

func (w *World) GetLeaderboard() []LeaderboardUser {
	w.mu.RLock()
	leaderboard := make([]LeaderboardUser, len(w.Cities))
	for i, c := range w.Cities {
		leaderboard[i] = LeaderboardUser{
			Username: c.Username,
			Score:    c.GetScore(),
		}
	}
	w.mu.RUnlock()

	// Sort the leaderboard by score in descending order
	sort.Slice(leaderboard, func(city1, city2 int) bool {
		return leaderboard[city1].Score > leaderboard[city2].Score
	})

	fmt.Println("leaderboard: ", leaderboard)
	return leaderboard
}

// Initializes a new world with an empty list of cities and a default environment
func NewWorld() *World {
	return &World{
		Cities:      []*City{},
		Environment: Resource{Type: EnvironmentType, Amount: 0},
	}
}

// Adds a new city to the world with the given username
func (w *World) AddCity(username string) *City {
	c := NewCityStandard(username)
	w.mu.Lock()
	w.Cities = append(w.Cities, c)
	w.mu.Unlock()
	return c
}

// Loads a city from the database and adds it to the world
func (w *World) LoadCityIntoWorld(db *database.GormDatabase, username string) (*City, error) {
	c, err := LoadCity(db, username)
	if c != nil {
		w.mu.Lock()
		w.Cities = append(w.Cities, c)
		w.mu.Unlock()
	}

	return c, err
}

// Saves the city with the given username to the database
func (w *World) SaveUserCity(db *database.GormDatabase, username string) {
	var city *City
	w.mu.RLock()
	defer w.mu.RUnlock()
	for i, c := range w.Cities {
		if c.Username == username {
			city = w.Cities[i]
			city.SaveCity(db)
			return
		}
	}
}

// Removes a city (by username) from the world
func (w *World) RemoveCity(username string) {
	newCities := make([]*City, 0, len(w.Cities))
	w.mu.RLock()
	for _, c := range w.Cities {
		if c == nil || c.Username != username {
			newCities = append(newCities, c)
		}
	}
	w.mu.RUnlock()

	w.mu.Lock()
	w.Cities = newCities
	w.mu.Unlock()
}

func (w *World) GetCityByUsername(username string) *City {
	w.mu.RLock()
	defer w.mu.RUnlock()

	for _, c := range w.Cities {
		if c.Username == username {
			return c
		}
	}
	return nil
}

// Ticks all citiies
func (w *World) Tick() {
	var pollutionChange int
	w.mu.RLock()
	for _, c := range w.Cities {
		pollutionChange += c.TickCity()
	}
	w.mu.RUnlock()

	w.mu.Lock()
	w.Environment.Amount += pollutionChange
	w.mu.Unlock()
}

// Returns the user+global status
// TODO: probably a better way to fill the different arrays, do later
func (w *World) GetStatus(username string) Status {
	status := Status{
		OwnedBuildings:    make([]JsonBuilding, 0),
		NotOwnedBuildings: []string{},
		PrivateResources:  make(map[string]int),
		GlobalResources:   make(map[string]int),
		Leaderboard:       w.GetLeaderboard(),
	}

	// NOTE: dont forget to add buildings here aswell
	// might be a better way to do this, maybe as a veriable in World??
	allBuildingsAvailable := []string{
		"sawmill",
		"mine",
		"coalplant",
		"solarfarm",
		"windturbine",
		"nuclearplant",
	}

	// add all to notOwned first
	status.NotOwnedBuildings = append(status.NotOwnedBuildings, allBuildingsAvailable...) // basically copys

	var city *City
	w.mu.RLock()
	for i, c := range w.Cities {
		if c.Username == username {
			city = w.Cities[i]
			break
		}
	}

	if city == nil {
		// Populate global resources from the World structure
		// NOTE: should not be possible though cause cant be logged in and not have a city
		status.GlobalResources[w.Environment.Type.String()] = w.Environment.Amount
		return status
	}

	// of owned move to owned and remvoe from not owned
	for _, building := range city.Buildings {
		status.OwnedBuildings = append(status.OwnedBuildings, building.GetJsonBuilding())

		// Remove from notowned
		for i, name := range status.NotOwnedBuildings {
			if name == building.GetName() {
				status.NotOwnedBuildings = slices.Delete(status.NotOwnedBuildings, i, i+1)
				break
			}
		}
	}
	for resourceType, amount := range city.Resources {
		status.PrivateResources[resourceType.String()] = amount
	}
	w.mu.RUnlock()

	w.mu.Lock()
	// Populate global resources from the World structure
	status.GlobalResources[w.Environment.Type.String()] = w.Environment.Amount
	w.mu.Unlock()

	return status
}

func (w *World) GetCity(username string) *City {
	w.mu.RLock()
	defer w.mu.RUnlock()
	for _, c := range w.Cities {
		if c.Username == username {
			return c
		}
	}
	return nil
}
