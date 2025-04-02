package models

type World struct {
	Cities []*City
	Environment Resource
	
}

type Status struct {
	ownedBuildings []string
	notOwnedBuilding []string
	privateResources map[string]int
	globalResources map[string]int
}

func NewWorld() *World {
	return &World{
		Cities: []*City{},
		Environment: Resource{Type: EnvironmentType, Amount: 0},
	}
}

func(w *World) AddCity(username string) *City{

	c := NewCity(username)
	w.Cities = append(w.Cities, c)

	return c
}

func(w *World) Tick() []Resource {
	var pollutionChange int;
	for _, c := range w.Cities {
        pollutionChange += c.TickCity()
    }
	w.Environment.Amount += pollutionChange
	return []Resource{w.Environment}
}


func (w *World) GetStatus(username string) Status {
	status := Status{
		ownedBuildings:   []string{},
		notOwnedBuilding: []string{},
		privateResources: make(map[string]int),
		globalResources:  make(map[string]int),
	}

	allBuildingTypes := []BuildingType{
		SawmillType, MineType, CoalplantType, SolarFarmType, WindTurbineType, NuclearPlantType,
	}

	for _, buildingType := range allBuildingTypes {
		status.notOwnedBuilding = append(status.notOwnedBuilding, buildingType.String())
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
		status.globalResources[w.Environment.Type.String()] = w.Environment.Amount
		return status
	}

	for _, buildingWrapper := range city.Buildings {
		buildingName := buildingWrapper.Type.String()

		status.ownedBuildings = append(status.ownedBuildings, buildingName)

		for i, name := range status.notOwnedBuilding {
			if name == buildingName {
				status.notOwnedBuilding = append(status.notOwnedBuilding[:i], status.notOwnedBuilding[i+1:]...)
				break
			}
		}
	}

	for resourceType, amount := range city.Resources {
		status.privateResources[resourceType.String()] = amount
	}

	// Populate global resources from the World structure
	status.globalResources[w.Environment.Type.String()] = w.Environment.Amount
	
	return status
}
