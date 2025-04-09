package models

import (
	"CarbonQuest/database"
)

type World struct {
	Cities      []*City
	Environment Resource
}

// A status is owned buildings, not owned buildings, private and global resources, the purpose is that it
// has all the data that needs to show in the front end, and is sent to the front end every tick
type Status struct {
	OwnedBuildings    []string       `json:"ownedBuildings"`
	NotOwnedBuildings []string       `json:"notOwnedBuildings"`
	PrivateResources  map[string]int `json:"privateResources"`
	GlobalResources   map[string]int `json:"globalResources"`
}

// Initializes a new world with an empty list of cities and a default environment
func NewWorld() *World {
	return &World{
		Cities:      []*City{},
		Environment: Resource{Type: EnvironmentType, Amount: 0},
	}
}

// Adds a new city to the world with the given username
// TODO: ändra namn
func (w *World) AddCity(username string) *City {
	c := NewCityStandard(username)
	w.Cities = append(w.Cities, c)

	return c
}

// Loads a city from the database and adds it to the world
func (w *World) LoadCityIntoWorld(db *database.GormDatabase, username string) (*City, error) {
	c, err := LoadCity(db, username)
	if c != nil {
		w.Cities = append(w.Cities, c)
	}

	return c, err
}

// TODO: ändra saveCity till att vara en metod för city object
// Saves the city with the given username to the database
func (w *World) SaveUserCity(db *database.GormDatabase, username string) {
	var city *City
	for i, c := range w.Cities {
		if c.Username == username {
			city = w.Cities[i]
			city.SaveCity(db)
			return
		}
	}
} 

// TODO: slices.Delete
// Removes a city by creating a new slice and appending all the cities except the one to delete, and returns the new slice
func (w *World) RemoveCity(username string){
	newCities := make([]*City, 0, len(w.Cities))
	for _, c := range w.Cities {
		if c == nil || c.Username != username {
			newCities = append(newCities, c)
		}
	}
	w.Cities = newCities
}

// Ticks all citiies and returns the updated global resources
// TODO: ta bort return 
func (w *World) Tick() []Resource {
	var pollutionChange int
	for _, c := range w.Cities {
		pollutionChange += c.TickCity()
	}
	w.Environment.Amount += pollutionChange
	return []Resource{w.Environment}
}

// Returns the user+global status
func (w *World) GetStatus(username string) Status {
	status := Status{
		OwnedBuildings:    []string{},
		NotOwnedBuildings: []string{},
		PrivateResources:  make(map[string]int),
		GlobalResources:   make(map[string]int),
	}

	allBuildingTypes := []BuildingType{
		SawmillType, MineType, CoalplantType, SolarFarmType, WindTurbineType, NuclearPlantType,
	}

	for _, buildingType := range allBuildingTypes {
		status.NotOwnedBuildings = append(status.NotOwnedBuildings, buildingType.String())
	}

	var city *City
	for i, c := range w.Cities {
		if c.Username == username {
			city = w.Cities[i]
			break
		}
	}

	if city == nil {
		// Populate global resources from the World structure
		status.GlobalResources[w.Environment.Type.String()] = w.Environment.Amount
		return status
	}

	for _, buildingWrapper := range city.Buildings {
		buildingName := buildingWrapper.Type.String()

		status.OwnedBuildings = append(status.OwnedBuildings, buildingName)

		for i, name := range status.NotOwnedBuildings {
			if name == buildingName {
				status.NotOwnedBuildings = append(status.NotOwnedBuildings[:i], status.NotOwnedBuildings[i+1:]...)
				break
			}
		}
	}

	for resourceType, amount := range city.Resources {
		status.PrivateResources[resourceType.String()] = amount
	}

	// Populate global resources from the World structure
	status.GlobalResources[w.Environment.Type.String()] = w.Environment.Amount

	return status
}
