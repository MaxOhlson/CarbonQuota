package models

import (
	"CarbonQuest/database"
)

/// Bootstrap module
/// passed at beginning to connecting client to inform about prices etc.

// / Boostrap information about building
type BootStrapBuilding struct {
	Citizens    int        `json:"citizens"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Price       []Resource `json:"price"`
	Resources   []Resource `json:"resources"`
	Footprint   int        `json:"footprint"`
}

// / Top level information
type BootStrap struct {
	StrapBuildings    []BootStrapBuilding `json:"strapBuildings"`
	Status            Status              `json:"worldStatus"`
	MyMarketItems     []marketItemInfoMSG `json:"myMarketItems"`
	GlobalMarketItems []marketItemInfoMSG `json:"globalMarketItems"`
	ResourceValues    map[string]int      `json:"resourceValues"`
}

var DescMap = map[string]string{
	"sawmill":       "Feeds on trees and burps out planks. Warning: may harm beavers.",
	"mine":          "Automated drills extract deep-earth minerals, destabilizing crust layers and risking toxic exposure.",
	"coalplant":     "Burns ancient carbon nuggets to summon electricity and bad air quality.",
	"waterpump":     "Pumps water from the ground, but watch out for the occasional sinkhole!",
	"solarfarm":     "Harnesses the endless power of the sun to generate clean energy—no fuel, no noise, no regrets.",
	"windturbine":   "Spinning blades of destiny channel wind spirits into your toaster. Beware of falling birds!",
	"nuclearplant":  "Splits atoms to power your island, but watch out for the nuclear meltdown!",
	"forestdome":    "Blow away all your guilt by planting some beutiful trees in your city!",
	"recyclecenter": "Recycle all your left over materials to improve your environment one recycle at a time!",
}

// / Serializes world into JSON object 'BootStrap'
func (world *World) GetJsonBootStrap(db *database.GormDatabase, username string) BootStrap {
	buildings := []Building{
		NewSawmill(),
		NewMine(),
		NewCoalPlant(),
		NewWaterPump(),
		NewSolarFarm(),
		NewWindTurbine(),
		NewNuclearPlant(),
		NewForestDome(),
		NewRecycleCenter(),
	}

	var strapBuildings []BootStrapBuilding

	for _, b := range buildings {
		strapBuildings = append(strapBuildings, BootStrapBuilding{
			Name:        b.GetName(),
			Price:       b.GetCost(),
			Citizens:    b.GetCitizens(),
			Description: DescMap[b.GetName()],
			Resources:   b.GetTickChange(),
			Footprint:   b.GetFootprint(),
		})
	}
	myMarketItems, globalMarketItems := world.GetAllMarketItems(username)
	return BootStrap{
		StrapBuildings:    strapBuildings,
		Status:            world.GetStatus(db, username),
		MyMarketItems:     myMarketItems,
		GlobalMarketItems: globalMarketItems,
		ResourceValues:    world.GetResourceValues(),
	}
}
