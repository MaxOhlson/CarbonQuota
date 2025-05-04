package models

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
}

type marketItemInfoMSG struct {
	Resource string `json:"resource"`
	Quantity int    `json:"quantity"`
	Cost     int    `json:"cost"`
	Id       int    `json:"id"`
	Seller   string `json:"seller"`
}

func (world *World) getAllMarketItems(username string) ([]marketItemInfoMSG, []marketItemInfoMSG) {
	var myMarketItems []marketItemInfoMSG
	var globalMarketItems []marketItemInfoMSG

	for _, city := range world.Cities {
		for _, m := range city.Market {
			item := marketItemInfoMSG{
				Resource: m.ResourceType.String(),
				Quantity: m.Quantity,
				Cost:     m.Price,
				Id:       m.Id,
				Seller:   city.Username,
			}
			if city.Username == username {
				myMarketItems = append(myMarketItems, item)
			} else {
				globalMarketItems = append(globalMarketItems, item)
			}
		}
	}

	return myMarketItems, globalMarketItems
}

var DescMap = map[string]string{
	"sawmill":      "Feeds on trees and burps out planks. Warning: may harm beavers.",
	"mine":         "Automated drills extract deep-earth minerals, destabilizing crust layers and risking toxic exposure.",
	"coalplant":    "Burns ancient carbon nuggets to summon electricity and bad air quality.",
	"solarfarm":    "Harnesses the endless power of the sun to generate clean energy—no fuel, no noise, no regrets.",
	"windturbine":  "Spinning blades of destiny channel wind spirits into your toaster. Beware of falling birds!",
	"nuclearplant": "Splits atoms to power your island, but watch out for the nuclear meltdown!",
}

// / Serializes world into JSON object 'BootStrap'
func (world *World) GetJsonBootStrap(username string) BootStrap {
	buildings := []Building{
		NewSawmill(),
		NewMine(),
		NewCoalPlant(),
		NewSolarFarm(),
		NewWindTurbine(),
		NewNuclearPlant(),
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
	myMarketItems, globalMarketItems := world.getAllMarketItems(username)
	return BootStrap{
		StrapBuildings:    strapBuildings,
		Status:            world.GetStatus(username),
		MyMarketItems:     myMarketItems,
		GlobalMarketItems: globalMarketItems,
	}
}
