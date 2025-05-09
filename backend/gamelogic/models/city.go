package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Global variables
// TODO: Some of these should be in world or server, it just makes more sense
const carbonHalfLifeTicks = 10

var (
	startingElectricityGeneration = 200
	startingMoneyGeneration       = 200
	startingMoney                 = 20000
	startingCitizens              = 100
	carbonHalfLifeTicksLeft       = 10
)

// A City and all the information in contains
type City struct {
	ID                        uint
	Username                  string
	ElectricityTickGeneration int
	MoneyTickGeneration       int
	Buildings                 []Building
	Resources                 map[ResourceType]int
	Honor                     Honor
	Ticks                     int
}

// Made to have everything we actually wanna save in city struct
type JsonCity struct {
	ID                        uint `gorm:"primaryKey"`
	Username                  string
	ElectricityTickGeneration int
	MoneyTickGeneration       int
	BuildingsJSON             string
	ResourcesJSON             string
	HonorJSON                 string
	Ticks                     int
}

// binder till detta table, så inte gorm gör det automatiskt, hade problem att det blev fel city som laddades in
func (JsonCity) TableName() string {
	return "json_cities"
}

func (c *City) GetScore() int {
	money := c.Resources[MoneyType]
	citizens := c.Resources[CitizensType] + c.GetTotalWorkingCitizens()
	honorLevel := c.Honor.HonorLevel

	// Calculate total building value
	totalBuildingValue := 0
	for _, building := range c.Buildings {
		for _, resource := range building.GetCost() {
			if resource.Type == MoneyType {
				totalBuildingValue += resource.Amount
			}
		}
	}

	return (money+totalBuildingValue)/100 + (honorLevel * 1000) + (citizens * 20)
}

func NewCityStandard(username string, w *World) *City {
	startingResources := map[ResourceType]int{
		CitizensType:        startingCitizens,
		MoneyType:           startingMoney,
		TreeType:            0,
		SteelType:           0,
		ElectricityType:     startingElectricityGeneration,
		WaterType:           0,
		PollutionType:       0,
		CarbonFootprintType: 0,
		CoalType:            0,
	}
	c := City{
		Username:                  username,
		Buildings:                 []Building{},
		Resources:                 startingResources,
		ElectricityTickGeneration: startingElectricityGeneration,
		MoneyTickGeneration:       startingMoneyGeneration,
	}

	c.Buildings = append(c.Buildings, NewWaterPump())
	return &c
}

// Creates a new city, returns a pointer to the new city
func NewCity(username string, money int, startingCitizens int, ElectrcityTickGeneration int) *City {
	resources := map[ResourceType]int{MoneyType: money, CitizensType: startingCitizens, ElectricityType: 0, TreeType: 0, PollutionType: 0}

	c := City{
		Username:                  username,
		Buildings:                 []Building{},
		Resources:                 resources,
		ElectricityTickGeneration: ElectrcityTickGeneration,
		MoneyTickGeneration:       startingMoneyGeneration,
	}

	// Add starting buildings
	c.Buildings = append(c.Buildings, NewWaterPump())
	return &c
}

// Translate functions to be able to save in DB
func (c *City) ToJsonCity() *JsonCity {
	jsonBuildings := make([]JsonBuilding, 0, len(c.Buildings))
	for _, b := range c.Buildings {
		jsonBuildings = append(jsonBuildings, b.GetJsonBuilding())
	}

	// serialize the advanced struct to json strings
	resourcesJSON, _ := json.Marshal(c.Resources)
	buildingsJSON, _ := json.Marshal(jsonBuildings)
	honorJSON, _ := json.Marshal(c.Honor)

	return &JsonCity{
		ID:                        c.ID,
		Username:                  c.Username,
		ElectricityTickGeneration: c.ElectricityTickGeneration,
		MoneyTickGeneration:       c.MoneyTickGeneration,
		ResourcesJSON:             string(resourcesJSON),
		BuildingsJSON:             string(buildingsJSON),
		HonorJSON:                 string(honorJSON),
		Ticks:                     c.Ticks,
	}
}

func FromJsonCity(db *JsonCity) *City {
	var resources map[ResourceType]int
	var dbBuildings []JsonBuilding
	var buildings []Building
	var honor Honor

	// deserialize from json stringsback to map etc
	json.Unmarshal([]byte(db.ResourcesJSON), &resources)
	json.Unmarshal([]byte(db.BuildingsJSON), &dbBuildings)
	json.Unmarshal([]byte(db.HonorJSON), &honor)

	// recreate the buildings from json string (from database)
	for _, b := range dbBuildings {
		switch b.Name {
		case "sawmill":
			s := NewSawmill()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "mine":
			s := NewMine()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "coalplant":
			s := NewCoalPlant()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "solarfarm":
			s := NewSolarFarm()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "windturbine":
			s := NewWindTurbine()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "nuclearplant":
			s := NewNuclearPlant()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "recyclecenter":
			s := NewRecycleCenter()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "forestdome":
			s := NewForestDome()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)

		case "waterpump":
			s := NewWaterPump()
			s.Citizens = b.Citizens
			buildings = append(buildings, s)
		}
	}

	return &City{
		ID:                        db.ID,
		Username:                  db.Username,
		ElectricityTickGeneration: db.ElectricityTickGeneration,
		MoneyTickGeneration:       db.MoneyTickGeneration,
		Resources:                 resources,
		Buildings:                 buildings,
		Honor:                     honor,
		Ticks:                     db.Ticks,
	}
}

// SaveCity saves the city to the database
func (c *City) SaveCity(db Database) error {
	if db == nil {
		return errors.New("database is not initialized")
	}

	// Have to save the new id to the city id at first insert, otherwise it will still be 0 and generate a new row
	var err error
	jsonCity := c.ToJsonCity()
	if c.ID != 0 {
		err = db.Save(jsonCity)
	} else {
		err = db.Create(jsonCity)
		if err == nil {
			c.ID = jsonCity.ID
		}
	}

	// Debug print
	// fmt.Println("saving jsoncity: ", jsonCity, " objekt id: ", c.ID)

	return err // return the error directly
}

// LoadCity loads a city from the database by username
func LoadCity(db Database, username string) (*City, error) {
	var jsonCity JsonCity
	if err := db.First(&jsonCity, "username = ?", username).Error; err != nil {
		return nil, err
	}
	return FromJsonCity(&jsonCity), nil
}

// Checks if the city can apply the changes from the buildings
func (c *City) CanApplyChanges(changes []Resource, w *World) (bool, string) {
	for _, change := range changes {
		// not a limitation
		if change.Type == PollutionType || change.Type == CarbonFootprintType {
			continue
		}

		// Check if the city has enough resources
		if c.Resources[change.Type]+change.Amount < 0 {
			return false, fmt.Sprintf("Not enough %s", change.Type)
		}

		// Check if the change exceeds the resource limit
		if change.Type == TreeType || change.Type == CoalType || change.Type == SteelType {
			limit := w.GetLimits(change.Type)
			if change.Amount > limit {
				return false, fmt.Sprintf("Not enough %s left in the world", change.Type)
			}
		}
	}
	return true, ""
}

// TickCity ticks the city, updating its resources and buildings, returns new pollution
func (c *City) TickCity(w *World) int {
	// Generate Energy, 20* sawmill cost, perhaps a good balance
	c.Resources[ElectricityType] += c.ElectricityTickGeneration
	// Generate money, 20 per tick CAN BE CHANGED
	c.Resources[MoneyType] += c.MoneyTickGeneration

	// Loop through the buildings
	for _, building := range c.Buildings {
		// Get the changes from the building's tick
		changes := building.Tick()

		// Check if the changes can be applied
		canApply, errorMsg := c.CanApplyChanges(changes, w)
		if !canApply {
			building.SetCitizens(0, c) // Reset citizens if the changes cannot be applied
			fmt.Printf("All citizens left from building %s: %s\n", building.GetName(), errorMsg)
			continue
		}

		// Process the changes
		for _, change := range changes {
			c.Resources[change.Type] += change.Amount
			w.ChangeLimit(change.Type, change.Amount)
		}
	}

	c.Resources[CarbonFootprintType] = max(0, c.Resources[CarbonFootprintType]+c.Resources[PollutionType])

	// id it tie to half the CarbonFootprint
	carbonHalfLifeTicksLeft -= 1
	if carbonHalfLifeTicksLeft <= 0 {
		oldCF := c.Resources[CarbonFootprintType]
		c.Resources[CarbonFootprintType] = int(float64(oldCF) / 1.2)
		// reset counter for half
		carbonHalfLifeTicksLeft = carbonHalfLifeTicks
	}

	c.Ticks += 1
	c.Honor.HonorValue = (c.Honor.HonorValue + c.Resources[CarbonFootprintType]) / 2
	// TODO: hitta bättre formel för honorLevel
	if c.Honor.HonorValue > 10000 {
		c.Honor.HonorLevel = 1
	} else if c.Honor.HonorValue > 5000 {
		c.Honor.HonorLevel = 2
	} else if c.Honor.HonorValue > 1000 {
		c.Honor.HonorLevel = 3
	} else if c.Honor.HonorValue > 500 {
		c.Honor.HonorLevel = 4
	} else {
		c.Honor.HonorLevel = 5
	}

	// Calculate Pollution
	return c.Resources[CarbonFootprintType]
}

func (c *City) SetCitizensBuilding(buildingString string, citizens int) (bool, string) {
	// check if building exist and update it if it does
	for _, b := range c.Buildings {
		if b.GetName() == buildingString {
			// Calculate available citizens by adding back currently assigned citizens
			availableCitizens := c.Resources[CitizensType] + b.GetCitizens()
			if availableCitizens >= citizens {
				// Get the base changes that would occur in one tick
				baseChanges := b.GetTickChange()

				// Calculate the actual changes based on number of citizens
				for _, change := range baseChanges {
					// Skip pollution and carbon footprint as they don't need to be checked
					if change.Type == PollutionType || change.Type == CarbonFootprintType {
						continue
					}

					// Calculate the total change for this resource with the new number of citizens
					totalChange := change.Amount * citizens

					// If the change is negative (resource consumption) and we don't have enough
					if totalChange < 0 && c.Resources[change.Type] < -totalChange {
						return false, fmt.Sprintf("Error: Not enough %s to set citizens", change.Type)
					}
				}

				return b.SetCitizens(citizens, c), "Successfully set citizens"
			} else {
				return false, "Error: Not enough citizens"
			}
		}
	}
	// no building found
	return false, "Error: Building not found"
}

// Constructs a building in a city, returning a bool to indicate success
func (c *City) ConstructBuilding(buildingString string) bool {
	// Check if building exists
	for _, b := range c.Buildings {
		if b.GetName() == buildingString {
			return false
		}
	}
	var building Building
	switch buildingString {
	case "sawmill":
		building = NewSawmill()
	case "mine":
		building = NewMine()
	case "coalplant":
		building = NewCoalPlant()
	case "solarfarm":
		building = NewSolarFarm()
	case "windturbine":
		building = NewWindTurbine()
	case "nuclearplant":
		building = NewNuclearPlant()
	case "recyclecenter":
		building = NewRecycleCenter()
	case "forestdome":
		building = NewForestDome()
	default:
		return false
		// TODO: more buildings
	}

	cost := building.GetCost()

	// Check if the city has enough resources (ignoring pollution)
	for _, resource := range cost {
		if resource.Type == PollutionType {
			continue
		}

		if c.Resources[resource.Type] < resource.Amount {
			return false
		}
	}

	// Apply the cost
	for _, resource := range cost {
		if resource.Type == PollutionType {
			c.Resources[resource.Type] += resource.Amount
		} else {
			c.Resources[resource.Type] -= resource.Amount
		}
	}

	c.Buildings = append(c.Buildings, building)
	// debug print
	fmt.Println("buildings efter vi köpt en: ", c.Buildings)

	return true
}

func (c *City) GetHonorLevel() int {
	return c.Honor.HonorLevel
}

func (c *City) GetTotalWorkingCitizens() int {
	totalWorking := 0
	for _, building := range c.Buildings {
		totalWorking += building.GetCitizens()
	}
	return totalWorking
}
