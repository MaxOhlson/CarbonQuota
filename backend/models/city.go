package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Global variables
// TODO: Some of these should be in world or server, it just makes more sense

var startingElectricityGeneration = 200
var startingMoney = 20000
var startingCitizens = 100

// An item for sale
type MarketItem struct {
	ResourceType ResourceType
	Quantity     int
	Price        int
}

// TODO: Make a new struct with all the JSON things ?

// A City and all the information in contains
type City struct {
	ID                        uint `gorm:"primaryKey"`
	Username                  string
	BuildingsJSON             string `gorm:"column:buildings_json"`
	ResourcesJSON             string `gorm:"column:resources_json"`
	MarketJSON                string `gorm:"column:market_json"`
	ElectricityTickGeneration int
	Buildings                 []Building
	Resources                 map[ResourceType]int
	Market                    []MarketItem
}

// Adds an item from the city to its market, returning a bool to indicate success
func (c *City) AddToMarket(resourceType ResourceType, quantity int, price int) bool {
	if c.Resources[resourceType] < quantity {
		return false
	}
	c.Market = append(c.Market, MarketItem{
		ResourceType: resourceType,
		Quantity:     quantity,
		Price:        price,
	})
	c.Resources[resourceType] -= quantity
	return true
}

// Removes an item from the market to its city, returning a bool to indicate success
func (c *City) RemoveFromMarket(index int) bool {
	if index < 0 || index >= len(c.Market) {
		return false
	}
	c.Market = append(c.Market[:index], c.Market[index+1:]...) // slice by index
	return true
}

func NewCityStandard(username string) *City {
	var startingResources = map[ResourceType]int{
		MoneyType:    startingMoney,
		CitizensType: startingCitizens,
	}
	c := City{
		Username:                  username,
		Buildings:                 []Building{},
		Resources:                 startingResources,
		ElectricityTickGeneration: startingElectricityGeneration,
	}
	return &c
}

// Creates a new city, returns a pointer to the new city
func NewCity(username string, money int, startingCitizens int, ElectrcityTickGeneration int) *City {

	var resources = map[ResourceType]int{MoneyType: money, CitizensType: startingCitizens}

	c := City{
		Username:                  username,
		Buildings:                 []Building{},
		Resources:                 resources,
		ElectricityTickGeneration: ElectrcityTickGeneration,
	}

	return &c
}

// SaveCity saves the city to the database
func (c *City) SaveCity(db Database) error {
	if db == nil {
		return errors.New("database is not initialized")
	}

	// Marshal Buildings to JSON (now using BuildingWrapper)
	buildingsJSON, err := json.Marshal(c.Buildings)
	if err != nil {
		return fmt.Errorf("failed to marshal buildings: %v", err)
	}
	c.BuildingsJSON = string(buildingsJSON)

	// Marshal Resources to JSON
	resourcesJSON, err := json.Marshal(c.Resources)
	if err != nil {
		return fmt.Errorf("failed to marshal resources: %v", err)
	}
	c.ResourcesJSON = string(resourcesJSON)

	// Marshal Market to JSON
	marketJSON, err := json.Marshal(c.Market)
	if err != nil {
		return fmt.Errorf("failed to marshal market: %v", err)
	}
	c.MarketJSON = string(marketJSON)

	// Save to database
	if err := db.Save(c); err != nil {
		return fmt.Errorf("failed to save to database: %v", err)
	}

	return nil

}

// LoadCity loads a city from the database by username
func LoadCity(db Database, username string) (*City, error) {
	var city City
	if err := db.First(&city, "username = ?", username).Error; err != nil {
		return nil, err
	}

	// Unmarshal JSON into Buildings (now using BuildingWrapper)
	if err := json.Unmarshal([]byte(city.BuildingsJSON), &city.Buildings); err != nil {
		return nil, fmt.Errorf("failed to unmarshal buildings: %v", err)
	}

	// Unmarshal Resources from JSON
	if err := json.Unmarshal([]byte(city.ResourcesJSON), &city.Resources); err != nil {
		return nil, fmt.Errorf("failed to unmarshal resources: %v", err)
	}

	// Unmarshal Market from JSON
	if err := json.Unmarshal([]byte(city.MarketJSON), &city.Market); err != nil {
		return nil, fmt.Errorf("failed to unmarshal market: %v", err)
	}

	// Return the populated city
	return &city, nil
}

// Checks if the city can apply the changes from the buildings
func (c *City) canApplyChanges(changes []Resource) bool {
	for _, change := range changes {
		// not a limitation
		if change.Type == PollutionType {
			continue
		}

		// Check if the city has enough resources
		if c.Resources[change.Type]+change.Amount < 0 {
			return false
		}
	}
	return true
}

// TickCity ticks the city, updating its resources and buildings, returns new pollution
func (c *City) TickCity() int {
	// Generate Energy, 20* sawmill cost, perhaps a good balance
	c.Resources[ElectricityType] += c.ElectricityTickGeneration

	// Loop through the buildings
	for _, building := range c.Buildings {

		// Get the changes from the building's tick
		changes := building.Tick()

		// Check if the changes can be applied
		if !c.canApplyChanges(changes) {
			building.SetCitizens(0, c) // Reset citizens if the changes cannot be applied
			continue
		}

		// Process the changes
		for _, change := range changes {
			c.Resources[change.Type] += change.Amount
		}
	}

	// Calculate Pollution
	return c.Resources[PollutionType]
}

// Constructs a building in a city, returning a bool to indicate success
// TODO: change parameter to string
func (c *City) ConstructBuilding(buildingString string) bool {
	// Check creation cost

	var building Building
	switch buildingString {
		case "sawmill":
			building = NewSawmill()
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

	return true
}

