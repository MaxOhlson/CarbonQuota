package models

import (
	"CarbonQuest/database"
)

type World struct {
	Cities      []*City
	Environment Resource
}

type Status struct {
	OwnedBuildings    []string       `json:"ownedBuildings"`
	NotOwnedBuildings []string       `json:"notOwnedBuildings"`
	PrivateResources  map[string]int `json:"privateResources"`
	GlobalResources   map[string]int `json:"globalResources"`
}

func NewWorld() *World {
	return &World{
		Cities:      []*City{},
		Environment: Resource{Type: EnvironmentType, Amount: 0},
	}
}

func (w *World) AddCity(username string) *City {
	c := NewCity(username)
	w.Cities = append(w.Cities, c)

	return c
}

func (w *World) LoadCityIntoWorld(db *database.GormDatabase, username string) (*City, error) {
	c, err := LoadCity(db, username)
	if c != nil {
		w.Cities = append(w.Cities, c)
	}

	return c, err
}

func (w *World) SaveUserCity(db *database.GormDatabase, username string) {
	var city *City
	for i, c := range w.Cities {
		if c.Username == username {
			city = w.Cities[i]
			SaveCity(city, db)
			return
		}
	}
} 

func (w *World) RemoveCity(username string){
	newCities := make([]*City, 0, len(w.Cities))
	for _, c := range w.Cities {
		if c == nil || c.Username != username {
			newCities = append(newCities, c)
		}
	}
	w.Cities = newCities
}

func (w *World) Tick() []Resource {
	var pollutionChange int
	for _, c := range w.Cities {
		pollutionChange += c.TickCity()
	}
	w.Environment.Amount += pollutionChange
	return []Resource{w.Environment}
}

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
