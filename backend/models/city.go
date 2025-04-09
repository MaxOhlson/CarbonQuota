package models

import (
	"encoding/json"
	"errors"
	"fmt"
)

// An item for sale
type MarketItem struct {
	ResourceType ResourceType
	Quantity     int
	Price        int
}

// A City and all the information in contains
type City struct {
	ID                        uint `gorm:"primaryKey"`
	Username                  string
	BuildingsJSON             string `gorm:"column:buildings_json"`
	ResourcesJSON             string `gorm:"column:resources_json"`
	MarketJSON                string `gorm:"column:market_json"`
	ElectricityTickGeneration int
	Buildings                 []BuildingWrapper    `gorm:"-"` // Use BuildingWrapper slice instead of map
	Resources                 map[ResourceType]int `gorm:"-"`
	Market                    []MarketItem         `gorm:"-"`
}

// TODO: alla dessa funktioner ska kunna göras på ett city object

// Adds an item from the city to its market, returning a bool to indicate success
func AddToMarket(city *City, resourceType ResourceType, quantity int, price int) bool {
	if city.Resources[resourceType] < quantity {
		return false
	}
	city.Market = append(city.Market, MarketItem{
		ResourceType: resourceType,
		Quantity:     quantity,
		Price:        price,
	})
	city.Resources[resourceType] -= quantity
	return true
}
// TODO: alla dessa funktioner ska kunna göras på ett city object

// Removes an item from the market to its city, returning a bool to indicate success
func RemoveFromMarket(city *City, index int) bool {
	if index < 0 || index >= len(city.Market) {
		return false
	}
	city.Market = append(city.Market[:index], city.Market[index+1:]...) // slice by index
	return true
}

// TODO: dra ut saker till parametrar

// Creates a new city, returns a pointer to the new city
func NewCity(username string) *City {
	return &City{
		Username:  username,
		Buildings: []BuildingWrapper{},
		Resources: map[ResourceType]int{
			MoneyType:    20000,
			CitizensType: 100,
		},
		ElectricityTickGeneration: 200,
	}
}

// SaveCity saves the city to the database
func SaveCity(c *City, db Database) error{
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
	for _, BuildingWrapper := range c.Buildings {
		// Get the actual building
		building := BuildingWrapper.GetBuilding()

		if building == nil {
			continue
		}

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

// TODO: Refector into a general function using enum, ta bort buildingType som param
// Constructs a building in a city, returning a bool to indicate success 
func (c *City) ConstructBuilding(buildingType BuildingType, building Building) bool {
	// Check creation cost
	cost := building.GetCreationCost()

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

	// Wrap the building in a BuildingWrapper
	var buildingWrapper BuildingWrapper
	switch building := building.(type) {
	case *Sawmill:
		buildingWrapper = BuildingWrapper{Type: SawmillType, Sawmill: building}
	case *Mine:
		buildingWrapper = BuildingWrapper{Type: MineType, Mine: building}
	case *CoalPlant:
		buildingWrapper = BuildingWrapper{Type: CoalplantType, CoalPlant: building}
	case *NuclearPlant:
		buildingWrapper = BuildingWrapper{Type: NuclearPlantType, NuclearPlant: building}
	case *SolarFarm:
		buildingWrapper = BuildingWrapper{Type: SolarFarmType, SolarFarm: building}
	case *WindTurbine:
		buildingWrapper = BuildingWrapper{Type: WindTurbineType, WindTurbine: building}
	}

	// TODO:
	// bara för att se att det funkar ta bort sen
	building.SetCitizens(1, c)

	// Add the wrapped building to the city's Buildings map
	c.Buildings = append(c.Buildings, buildingWrapper)

	return true
}

//Constructs a Sawmill
func (c *City) ConstructSawmill() bool {
	sawmill := NewSawmill() // Create a new sawmill
	return c.ConstructBuilding(SawmillType, sawmill)
}

//Constructs a Mine
func (c *City) ConstructMine() bool {
	mine := NewMine() // Create a new mine
	return c.ConstructBuilding(MineType, mine)
}
