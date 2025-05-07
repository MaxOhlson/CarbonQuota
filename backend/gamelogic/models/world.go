package models

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"

	"CarbonQuest/database"
)

type World struct {
	Cities      []*City
	Environment Resource
	mu          sync.RWMutex
	MarketCount int
	Market      map[int]MarketItem
	Limits      []ResourceLimits
}
type ResourceLimits struct {
	ResourceType ResourceType
	Limit        int
}

// An item for sale
type MarketItem struct {
	ResourceType ResourceType
	Quantity     int
	Price        int
	Id           int
	Seller       string
	HonorLevel   int
}

// A message to send to the client with information about the market item
type marketItemInfoMSG struct {
	Resource   string `json:"resource"`
	Quantity   int    `json:"quantity"`
	Cost       int    `json:"cost"`
	Id         int    `json:"id"`
	Seller     string `json:"seller"`
	HonorLevel int    `json:"honorLevel"`
}

func (w *World) GetResourceValues() map[string]int {
	// NOTE: case sensitive, should be fixed
	ResourceValue := map[string]int{
		"Tree":        2,
		"Steel":       7,
		"Electricity": 1,
		"Coal":        4,
	}
	return ResourceValue
}

// Adds an item from the city to its market, returning a bool to indicate success
func (w *World) AddToMarket(seller string, resourceType ResourceType, quantity int, price int, honorLevel int) (bool, int) {
	if resourceType == MoneyType || quantity <= 0 || price <= 0 {
		return false, -1
	}
	c := w.GetCity(seller)

	fmt.Println("Adding to market: ", resourceType, quantity, price)
	if val, ok := c.Resources[resourceType]; !ok || val < quantity {
		return false, -1
	}
	marketItem := MarketItem{
		ResourceType: resourceType,
		Quantity:     quantity,
		Price:        price,
		Id:           w.MarketCount,
		Seller:       seller,
		HonorLevel:   honorLevel,
	}

	w.Market[w.MarketCount] = marketItem
	w.MarketCount += 1
	c.Resources[resourceType] -= quantity
	return true, marketItem.Id
}

// Removes an item from the market by marketItemId to its city, returning a bool to indicate success
func (w *World) RemoveMarketItem(id int) error {
	if _, ok := w.Market[id]; !ok {
		return errors.New("market item not found")
	}
	c := w.GetCity(w.Market[id].Seller)
	c.Resources[w.Market[id].ResourceType] += w.Market[id].Quantity
	delete(w.Market, id)
	return nil
}

func (w *World) SellToSystem(resource string, quantity int, seller *City) error {
	resourceType, err := ToResourceType(resource)
	if err != nil {
		return err
	}

	if seller.Resources[resourceType] < quantity {
		return errors.New("not enough resources")
	}

	if quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	// NOTE: case sensitive, should be fixed
	seller.Resources[MoneyType] += quantity * w.GetResourceValues()[resource]

	seller.Resources[resourceType] -= quantity

	return nil
}

func (w *World) SellMarketItem(id int, buyer *City, seller *City) error {
	if seller.Username == buyer.Username {
		return errors.New("cannot sell to yourself")
	}
	if _, ok := w.Market[id]; !ok {
		return errors.New("market item not found")
	}
	if w.Market[id].HonorLevel > buyer.GetHonorLevel() {
		return errors.New("not enough honor level")
	}

	if buyer.Resources[MoneyType] < w.Market[id].Price {
		return errors.New("not enough money")
	}

	buyer.Resources[MoneyType] -= w.Market[id].Price
	seller.Resources[MoneyType] += w.Market[id].Price
	buyer.Resources[w.Market[id].ResourceType] += w.Market[id].Quantity
	delete(w.Market, id)

	return nil
}

func (world *World) GetAllMarketItems(username string) ([]marketItemInfoMSG, []marketItemInfoMSG) {
	var myMarketItems []marketItemInfoMSG
	var globalMarketItems []marketItemInfoMSG

	for _, m := range world.Market {
		item := marketItemInfoMSG{
			Resource: m.ResourceType.String(),
			Quantity: m.Quantity,
			Cost:     m.Price,
			Id:       m.Id,
			Seller:   m.Seller,
		}
		if m.Seller == username {
			myMarketItems = append(myMarketItems, item)
		} else {
			globalMarketItems = append(globalMarketItems, item)
		}
	}

	return myMarketItems, globalMarketItems
}

// A status is owned buildings, not owned buildings, private and global resources, the purpose is that it
// has all the data that needs to show in the front end, and is sent to the front end every tick
type Status struct {
	OwnedBuildings    []JsonBuilding    `json:"ownedBuildings"`
	NotOwnedBuildings []string          `json:"notOwnedBuildings"`
	PrivateResources  map[string]int    `json:"privateResources"`
	GlobalResources   map[string]int    `json:"globalResources"`
	Leaderboard       []LeaderboardUser `json:"leaderboard"`
	Honor             Honor             `json:"honor"`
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
		MarketCount: 0,
		Market:      make(map[int]MarketItem),
		Limits: []ResourceLimits{
			{ResourceType: TreeType, Limit: 100},
			{ResourceType: SteelType, Limit: 10000},
			{ResourceType: CoalType, Limit: 10000},
		},
	}
}

// Adds a new city to the world with the given username
func (w *World) AddCity(username string) *City {
	c := NewCityStandard(username, w)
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
var clock int = 0
func (w *World) Tick() {
	var pollutionChange int
	w.mu.RLock()
	for _, c := range w.Cities {
		pollutionChange += c.TickCity(w)
	}
	w.mu.RUnlock()

	clock++
	if clock == 100 {
		w.UpdateLimits(1000)
		clock = 0
	}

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
		"forestdome",
		"recyclecenter",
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

	status.Honor = city.Honor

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

func (w *World) UpdateLimits(perCity int) {	
	for i := range w.Limits {
		w.Limits[i].Limit += perCity * len(w.Cities)
	}
}

func (w *World) GetLimits(resourceType ResourceType) int {
	switch resourceType {
	case TreeType:
		return w.Limits[0].Limit
	case SteelType:
		return w.Limits[1].Limit
	case CoalType:
		return w.Limits[2].Limit
	default:
		// If the resource type is not recognized, return zero
		return -1
	}
}
func (w *World) ChangeLimit(resourceType ResourceType, ChangeAmount int)  {

	switch resourceType {
		case TreeType:
			fmt.Println("limit for trees", w.Limits[0].Limit)
			w.Limits[0].Limit -= ChangeAmount
		case SteelType:
			fmt.Println("limit for steel", w.Limits[1].Limit)
			w.Limits[1].Limit -= ChangeAmount
		case CoalType:
			fmt.Println("limit for coal", w.Limits[2].Limit)
			w.Limits[2].Limit -= ChangeAmount
		default:
			// If the resource type is not recognized, return zero
			fmt.Println("Resource type not recognized")
			return	
	}
}
