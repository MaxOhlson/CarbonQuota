package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"sync"

	"CarbonQuest/database"
)

type Player struct {
	Score           int
	Online          bool
	CarbonFootprint int
}

type World struct {
	ID                     uint
	Cities                 []*City           // bara inloggade Cities
	Players                map[string]Player // alla spelare
	Environment            Resource
	mu                     sync.RWMutex
	MarketCount            int
	Market                 map[int]MarketItem
	GlobalLimitedResources map[ResourceType]int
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
	OwnedBuildings         []JsonBuilding    `json:"ownedBuildings"`
	NotOwnedBuildings      []string          `json:"notOwnedBuildings"`
	PrivateResources       map[string]int    `json:"privateResources"`
	GlobalResources        map[string]int    `json:"globalResources"`
	GlobalLimitedResources map[string]int    `json:"globalLimitedResources"`
	Leaderboard            []LeaderboardUser `json:"leaderboard"`
	Honor                  Honor             `json:"honor"`
	TotalWorkingCitizens   int               `json:"totalWorkingCitizens"`
}

// Send a sorted list of users and their scores
type LeaderboardUser struct {
	Username string `json:"username"`
	Score    int    `json:"score"`
	Online   bool   `json:"online"`
}

func (w *World) GetLeaderboard() []LeaderboardUser {
	w.mu.RLock()
	leaderboard := make([]LeaderboardUser, 0, len(w.Players))
	for username, player := range w.Players {
		leaderboard = append(leaderboard, LeaderboardUser{
			Username: username,
			Score:    player.Score,
			Online:   player.Online,
		})
	}
	w.mu.RUnlock()

	// Sort the leaderboard by score in descending order
	sort.Slice(leaderboard, func(city1, city2 int) bool {
		return leaderboard[city1].Score > leaderboard[city2].Score
	})

	// fmt.Println("leaderboard: ", leaderboard)
	return leaderboard
}

// Initializes a new world with an empty list of cities and a default environment
func NewWorld() *World {
	return &World{
		ID:          1,
		Cities:      []*City{},
		Players:     make(map[string]Player),
		Environment: Resource{Type: EnvironmentType, Amount: 0},
		MarketCount: 0,
		Market:      make(map[int]MarketItem),
		GlobalLimitedResources: map[ResourceType]int{
			TreeType:  1000000,
			SteelType: 1000000,
			CoalType:  1000000,
			WaterType: 1000000,
		},
	}
}

// Adds a new city to the world with the given username
func (w *World) AddCity(username string) *City {
	c := NewCityStandard(username, w)
	w.mu.Lock()
	w.Cities = append(w.Cities, c)
	w.Players[username] = Player{
		Score:           c.GetScore(),
		Online:          true,
		CarbonFootprint: c.Resources[CarbonFootprintType],
	}
	w.mu.Unlock()
	return c
}

// Loads a city from the database and adds it to the world
func (w *World) LoadCityIntoWorld(db *database.GormDatabase, username string) (*City, error) {
	c, err := LoadCity(db, username)
	if c != nil {
		w.mu.Lock()
		w.Cities = append(w.Cities, c)
		w.Players[username] = Player{
			Score:           c.GetScore(),
			Online:          true,
			CarbonFootprint: c.Resources[CarbonFootprintType],
		}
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
	var city *City
	for _, c := range w.Cities {
		if c == nil || c.Username != username {
			newCities = append(newCities, c)
		}
		if c.Username == username {
			city = c
		}
	}
	w.mu.RUnlock()

	if city == nil {
		return
	}

	w.mu.Lock()
	w.Cities = newCities
	w.Players[username] = Player{
		Score:           city.GetScore(),
		Online:          false,
		CarbonFootprint: city.Resources[CarbonFootprintType],
	}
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
	w.mu.RLock()
	for _, c := range w.Cities {
		c.TickCity(w)
		w.Players[c.Username] = Player{
			Score:           c.GetScore(),
			Online:          true,
			CarbonFootprint: c.Resources[CarbonFootprintType],
		}
	}
	var totalCarbonFootprint int
	for _, player := range w.Players {
		totalCarbonFootprint += player.CarbonFootprint
	}

	w.mu.RUnlock()

	clock++
	if clock == 100 {
		w.UpdateLimits(1000)
		clock = 0
	}

	w.mu.Lock()
	w.Environment.Amount = totalCarbonFootprint
	w.mu.Unlock()
}

// Returns the user+global status
// TODO: probably a better way to fill the different arrays, do later
func (w *World) GetStatus(db *database.GormDatabase, username string) Status {
	status := Status{
		OwnedBuildings:         make([]JsonBuilding, 0),
		NotOwnedBuildings:      []string{},
		PrivateResources:       make(map[string]int),
		GlobalResources:        make(map[string]int),
		GlobalLimitedResources: make(map[string]int),
		Leaderboard:            w.GetLeaderboard(),
		TotalWorkingCitizens:   0,
	}

	// NOTE: dont forget to add buildings here aswell
	// might be a better way to do this, maybe as a veriable in World??
	allBuildingsAvailable := []string{
		"sawmill",
		"mine",
		"coalplant",
		"solarfarm",
		"waterpump",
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

	// if city is nil, then the user is not logged in
	wasLoggedOut := false
	var errLoadCity error
	if city == nil {
		w.mu.RUnlock()
		city, errLoadCity = w.LoadCityIntoWorld(db, username)
		wasLoggedOut = true
		w.mu.RLock()
	}

	if errLoadCity != nil {
		fmt.Println("Error no city to get status from")
		return status
	}

	// of owned move to owned and remvoe from not owned
	for _, building := range city.Buildings {
		status.OwnedBuildings = append(status.OwnedBuildings, building.GetJsonBuilding())
		status.TotalWorkingCitizens += building.GetCitizens()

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
	// Add all other global resources
	for resourceType, amount := range w.GlobalLimitedResources {
		status.GlobalLimitedResources[resourceType.String()] = amount
	}
	w.mu.Unlock()

	status.Honor = city.Honor

	if wasLoggedOut {
		w.SaveUserCity(db, username)
		w.RemoveCity(username)
	}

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
	for i := range w.GlobalLimitedResources {
		w.GlobalLimitedResources[i] += perCity * len(w.Cities)
	}
}

func (w *World) GetLimits(resourceType ResourceType) int {
	switch resourceType {
	case TreeType:
		return w.GlobalLimitedResources[TreeType]
	case SteelType:
		return w.GlobalLimitedResources[SteelType]
	case CoalType:
		return w.GlobalLimitedResources[CoalType]
	case WaterType:
		return w.GlobalLimitedResources[WaterType]
	default:
		// If the resource type is not recognized, return zero
		return -1
	}
}

func (w *World) ChangeLimit(resourceType ResourceType, ChangeAmount int) {
	switch resourceType {
	case TreeType:
		fmt.Println("limit for trees", w.GlobalLimitedResources[TreeType])
		w.GlobalLimitedResources[TreeType] -= ChangeAmount
	case SteelType:
		fmt.Println("limit for steel", w.GlobalLimitedResources[SteelType])
		w.GlobalLimitedResources[SteelType] -= ChangeAmount
	case CoalType:
		fmt.Println("limit for coal", w.GlobalLimitedResources[CoalType])
		w.GlobalLimitedResources[CoalType] -= ChangeAmount
	case WaterType:
		fmt.Println("limit for water", w.GlobalLimitedResources[WaterType])
		w.GlobalLimitedResources[WaterType] -= ChangeAmount
	default:
		// If the resource type is not recognized, return zero
		fmt.Println("Resource type not recognized: ", resourceType.String())
		return
	}
}

type JsonWorld struct {
	ID              uint `gorm:"primaryKey"`
	Environment     int
	MarketCount     int
	Market          string
	GlobalResources string
}

func (w *World) Save(db *database.GormDatabase) error {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var err error
	MarketJSON, err := json.Marshal(w.Market)
	if err != nil {
		return err
	}
	GlobalResourcesJSON, err := json.Marshal(w.GlobalLimitedResources)
	if err != nil {
		return err
	}
	JSONWorld := JsonWorld{
		ID:              w.ID,
		Environment:     w.Environment.Amount,
		MarketCount:     w.MarketCount,
		Market:          string(MarketJSON),
		GlobalResources: string(GlobalResourcesJSON),
	}
	err = db.Save(&JSONWorld)
	if err != nil {
		return err
	}

	for _, c := range w.Cities {
		err = c.SaveCity(db)
		if err != nil {
			return err
		}
	}

	return nil
}

func LoadWorld(db *database.GormDatabase) (*World, error) {
	w := NewWorld()

	JSONWorld := JsonWorld{
		ID: 1, // kan bara ha en värld
	}
	if err := db.First(&JSONWorld).Error; err != nil {
		return nil, err
	}

	w.ID = JSONWorld.ID
	w.Environment.Amount = JSONWorld.Environment
	w.MarketCount = JSONWorld.MarketCount

	jsonCities := []JsonCity{}
	if err := db.Find(&jsonCities).Error; err != nil {
		return nil, err
	}

	for _, jsonCity := range jsonCities {
		city := FromJsonCity(&jsonCity)
		w.Players[city.Username] = Player{
			Score:           city.GetScore(),
			Online:          false,
			CarbonFootprint: city.Resources[CarbonFootprintType],
		}
	}

	json.Unmarshal([]byte(JSONWorld.Market), &w.Market)
	json.Unmarshal([]byte(JSONWorld.GlobalResources), &w.GlobalLimitedResources)

	return w, nil
}

func (w *World) Migration() (
	bool,
	[]string, int,
	[]string, int,
	[]string, int,
	[]string, int,
) {
	bigRand := rand.IntN(3) + 3   // 3 - 5
	smallRand := rand.IntN(2) + 1 // 1 - 2

	var honor1 []*City
	var honor2 []*City
	var honor4 []*City
	var honor5 []*City

	// Loopar igenom och fyller på alla arrayerna med korrekta honors
	for _, c := range w.Cities {
		if c.Honor.HonorLevel == 1 {
			honor1 = append(honor1, c)
		} else if c.Honor.HonorLevel == 2 {
			honor2 = append(honor2, c)
		} else if c.Honor.HonorLevel == 4 {
			honor4 = append(honor4, c)
		} else if c.Honor.HonorLevel == 5 {
			honor5 = append(honor5, c)
		}
	}

	// Counts how many players with each honor level
	l1 := len(honor1)
	l2 := len(honor2)
	l4 := len(honor4)
	l5 := len(honor5)

	// check that 5 or 4 is non-empty,
	if l4 == 0 && l5 == 0 {
		return false, nil, 0, nil, 0, nil, 0, nil, 0
	}

	// check that 1 or 2 is non-empty,
	if l1 == 0 && l2 == 0 {
		return false, nil, 0, nil, 0, nil, 0, nil, 0
	}

	// from here on, both clusters have atleast 1 user in each.
	pool := 0

	// fill up the pool

	// lets start with honor 1,
	for _, c := range honor1 {
		// here big rand_int is used (3-5)
		cityAvailCitizens := c.Resources[CitizensType]
		if bigRand <= cityAvailCitizens {
			// we can take bigRand
			// remove from Citizens
			c.Resources[CitizensType] -= bigRand
			// add to pool
			pool += bigRand
		} else {
			// we can take cityAvailCitizens
			c.Resources[CitizensType] -= cityAvailCitizens
			pool += cityAvailCitizens
		}
	}

	for _, c := range honor2 {
		// here small rand_int is used (1-2)
		cityAvailCitizens := c.Resources[CitizensType]
		if smallRand <= cityAvailCitizens {
			// we can take smallRand
			// remove from Citizens
			c.Resources[CitizensType] -= smallRand
			// add to pool
			pool += smallRand
		} else {
			// we can take cityAvailCitizens
			c.Resources[CitizensType] -= cityAvailCitizens
			pool += cityAvailCitizens
		}
	}
	// check if there is any actual migration to do, else just return
	if pool == 0 {
		return false, nil, 0, nil, 0, nil, 0, nil, 0
	}

	// two integers,
	// 60% of pool, 40% of pool

	//
	honorFivePercent := 0.6
	honorFourPercent := 0.4
	if l4 == 0 {
		honorFivePercent = 1.0
		honorFourPercent = 0.0
	}
	if l5 == 0 {
		honorFourPercent = 1.0
		honorFivePercent = 0.0
	}

	// handle pool for honor 5
	l5pool := int(math.Ceil(float64(pool) * honorFivePercent))
	toGiveEach5 := 0
	if l5 > 0 {
		toGiveEach5 = l5pool / l5
	}
	for _, c := range honor5 {
		c.Resources[CitizensType] += toGiveEach5
	}

	// handle pool for honor 4
	l4pool := int(math.Ceil(float64(pool) * honorFourPercent))
	toGiveEach4 := 0
	if l4 > 0 {
		toGiveEach4 = l4pool / l4
	}

	for _, c := range honor4 {
		c.Resources[CitizensType] += toGiveEach4
	}

	names := func(cities []*City) []string {
		out := make([]string, len(cities))
		for i, c := range cities {
			out[i] = c.Username
		}
		return out
	}

	return true,
		names(honor1), bigRand,
		names(honor2), smallRand,
		names(honor4), toGiveEach4,
		names(honor5), toGiveEach5
}
