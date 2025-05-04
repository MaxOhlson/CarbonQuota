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
	startingMoney                 = 20000
	startingCitizens              = 100
	carbonHalfLifeTicksLeft       = 10
)

// An item for sale
type MarketItem struct {
	ResourceType ResourceType
	Quantity     int
	Price        int
	Id           int
}

// A City and all the information in contains
type City struct {
	ID                        uint
	Username                  string
	ElectricityTickGeneration int
	Buildings                 []Building
	Resources                 map[ResourceType]int
	Market                    map[int]MarketItem
	MarketCount               int
}

// Made to have everything we actually wanna save in city struct
type JsonCity struct {
	ID                        uint `gorm:"primaryKey"`
	Username                  string
	ElectricityTickGeneration int
	BuildingsJSON             string
	ResourcesJSON             string
	MarketJSON                string
}

// binder till detta table, så inte gorm gör det automatiskt, hade problem att det blev fel city som laddades in
func (JsonCity) TableName() string {
	return "json_cities"
}

// Adds an item from the city to its market, returning a bool to indicate success
func (c *City) AddToMarket(resourceType ResourceType, quantity int, price int) (bool, int) {
	if resourceType == MoneyType || quantity <= 0 || price <= 0 {
		return false, -1
	}
	fmt.Println("Adding to market: ", resourceType, quantity, price)
	if val, ok := c.Resources[resourceType]; !ok || val < quantity {
		return false, -1
	}
	marketItem := MarketItem{
		ResourceType: resourceType,
		Quantity:     quantity,
		Price:        price,
		Id:           c.MarketCount,
	}

	c.Market[c.MarketCount] = marketItem
	c.MarketCount += 1
	c.Resources[resourceType] -= quantity
	return true, marketItem.Id
}

// Removes an item from the market by marketItemId to its city, returning a bool to indicate success
func (c *City) RemoveFromMarket(id int) bool {
	if _, ok := c.Market[id]; !ok {
		return false
	}
	c.Resources[c.Market[id].ResourceType] += c.Market[id].Quantity
	delete(c.Market, id)
	return true
}

func (c *City) SellMarketItem(id int, buyer *City) error {
	if c.Username == buyer.Username {
		return errors.New("cannot sell to yourself")
	}
	if _, ok := c.Market[id]; !ok {
		return errors.New("market item not found")
	}
	if buyer.Resources[MoneyType] < c.Market[id].Price {
		return errors.New("not enough money")
	}

	buyer.Resources[MoneyType] -= c.Market[id].Price
	c.Resources[MoneyType] += c.Market[id].Price
	buyer.Resources[c.Market[id].ResourceType] += c.Market[id].Quantity
	delete(c.Market, id)

	return nil
}

func (c *City) GetScore() int {
	money := c.Resources[MoneyType]
	citizens := c.Resources[CitizensType]
	carbonFootprint := c.Resources[CarbonFootprintType]

	return (money + citizens) - carbonFootprint
}

func NewCityStandard(username string) *City {
	startingResources := map[ResourceType]int{
		MoneyType:           startingMoney,
		CitizensType:        startingCitizens,
		ElectricityType:     startingElectricityGeneration,
		TreeType:            0,
		PollutionType:       0,
		CarbonFootprintType: 0,
	}
	c := City{
		Username:                  username,
		Buildings:                 []Building{},
		Resources:                 startingResources,
		ElectricityTickGeneration: startingElectricityGeneration,
		Market:                    make(map[int]MarketItem),
	}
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
		Market:                    make(map[int]MarketItem),
	}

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
	marketJSON, _ := json.Marshal(c.Market)
	buildingsJSON, _ := json.Marshal(jsonBuildings)

	return &JsonCity{
		ID:                        c.ID,
		Username:                  c.Username,
		ElectricityTickGeneration: c.ElectricityTickGeneration,
		ResourcesJSON:             string(resourcesJSON),
		MarketJSON:                string(marketJSON),
		BuildingsJSON:             string(buildingsJSON),
	}
}

func FromJsonCity(db *JsonCity) *City {
	var resources map[ResourceType]int
	var market map[int]MarketItem
	var dbBuildings []JsonBuilding
	var buildings []Building

	// deserialize from json stringsback to map etc
	json.Unmarshal([]byte(db.ResourcesJSON), &resources)
	json.Unmarshal([]byte(db.MarketJSON), &market)
	json.Unmarshal([]byte(db.BuildingsJSON), &dbBuildings)

	fmt.Println("kallade på FromJsonCity, detta blev market", market)
	if market == nil {
		market = make(map[int]MarketItem)
	}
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
		}
	}

	return &City{
		ID:                        db.ID,
		Username:                  db.Username,
		ElectricityTickGeneration: db.ElectricityTickGeneration,
		Resources:                 resources,
		Market:                    market,
		Buildings:                 buildings,
	}
}

// SaveCity saves the city to the database
func (c *City) SaveCity(db Database) error {
	if db == nil {
		return errors.New("database is not initialized")
	}

	// Debug print
	fmt.Println("saving city: ", c)

	jsonCity := c.ToJsonCity()

	// Debug print
	fmt.Println("saving jsoncity: ", jsonCity)

	return db.Save(jsonCity) // return the error directly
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
func (c *City) CanApplyChanges(changes []Resource) bool {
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
		if !c.CanApplyChanges(changes) {
			building.SetCitizens(0, c) // Reset citizens if the changes cannot be applied
			continue
		}

		// Process the changes
		for _, change := range changes {
			c.Resources[change.Type] += change.Amount
		}
	}

	// CarbonFootprintType += c.Resources[PollutionType]
	c.Resources[CarbonFootprintType] += c.Resources[PollutionType]

	// id it tie to half the CarbonFootprint
	carbonHalfLifeTicksLeft -= 1
	if carbonHalfLifeTicksLeft <= 0 {
		oldCF := c.Resources[CarbonFootprintType]
		c.Resources[CarbonFootprintType] = int(float64(oldCF) / 1.2)
		// reset counter for half
		carbonHalfLifeTicksLeft = carbonHalfLifeTicks
	}

	// Calculate Pollution
	return c.Resources[PollutionType]
}

func (c *City) SetCitizensBuilding(buildingString string, citizens int) bool {
	// check if building exist and update it if it does
	for _, b := range c.Buildings {
		if b.GetName() == buildingString {
			return b.SetCitizens(citizens, c)
		}
	}
	// no building found
	return false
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
