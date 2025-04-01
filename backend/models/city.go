package models

import (
	"encoding/json"
	"errors"
)


type MarketItem struct {
	ResourceType ResourceType
	Quantity     int
	Price        int
}

type City struct {
	ID                       uint `gorm:"primaryKey"`
	Username                 string
	BuildingsJSON            string // Store buildings as JSON
	ResourcesJSON            string // Store resources as JSON
	ElectricityTickGeneration int
	Buildings                map[BuildingType][]Building
	Resources                map[ResourceType]int
	Market					 []MarketItem
}

func AddToMarket(city *City, resourceType ResourceType, quantity int, price int) bool {
	if (city.Resources[resourceType] < quantity) {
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

func RemoveFromMarket(city *City, index int) bool {
	if index < 0 || index >= len(city.Market) {
        return false
    }
    city.Market = append(city.Market[:index], city.Market[index+1:]...) // slice by index
    return true
}

func NewCity(username string) *City {
	return &City{
		Username:  username,
		Buildings: make(map[BuildingType][]Building),
		Resources: map[ResourceType]int{
			MoneyType:    20000,
			CitizensType: 100,
		},
		ElectricityTickGeneration: 200,
	}
}


// Database Query
func SaveCity(c *City, db Database) error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	// Serialize Buildings and Resources to JSON
	buildingsJSON, err := json.Marshal(c.Buildings)
	if err != nil {
		return err
	}
	c.BuildingsJSON = string(buildingsJSON)

	resourcesJSON, err := json.Marshal(c.Resources)
	if err != nil {
		return err
	}
	c.ResourcesJSON = string(resourcesJSON)

	return db.Save(c)
}

// LoadCity loads a city from the database by username
func LoadCity(db Database, username string) (*City, error) {
	var city City
	if err := db.First(&city, "username = ?", username).Error; err != nil {
		return nil, err
	}

	// Deserialize Buildings and Resources from JSON
	if err := json.Unmarshal([]byte(city.BuildingsJSON), &city.Buildings); err != nil {
		return nil, errors.New("failed to unmarshal buildings: " + err.Error())
	}
	if err := json.Unmarshal([]byte(city.ResourcesJSON), &city.Resources); err != nil {
		return nil, errors.New("failed to unmarshal resources: " + err.Error())
	}

	// Return the populated city
	return &city, nil
}



func canApplyChanges(c *City, changes []Resource) bool {
    for _, change := range changes {
        //not a limitation
        if change.Type == PollutionType {
            continue
        }

        // Check if the city has enough resources
        if c.Resources[change.Type] + change.Amount < 0 {
            return false 
        }
    }
    return true 
}

func TickCity(c *City) int{

	//generate Energy, 20* sawmill cost, perhaps a good balance
	c.Resources[ElectricityType] += c.ElectricityTickGeneration;	

	for _, buildingCategory := range c.Buildings {
        for _, building := range buildingCategory {
            changes := building.Tick()
            
			if !canApplyChanges(c, changes) {
			    building.SetCitizens(0, c)
				continue
			}

            // Process the changes
            for _, change := range changes {
                c.Resources[change.Type] += change.Amount
            }
        }
    }

	//calculate Pollution
	return c.Resources[PollutionType];
}

//TODO: Refector into a general function using enum 

func ConstructSawmill(c *City) bool{

	//check cost
	sawmill := NewSawmill()
	cost := sawmill.GetCreationCost()

	for _, resource := range cost {
		//not a limitation
		if resource.Type == PollutionType {
			continue
		}

		if c.Resources[resource.Type] < resource.Amount {
			return false
		}
	}

	//apply cost, user can construct the ConstructSawmill
	
	for _, resource := range cost {
		if resource.Type == PollutionType {
			c.Resources[resource.Type] += resource.Amount
		} else {
			c.Resources[resource.Type] -= resource.Amount
		}
	}
	
	// add sawmill to city
	c.Buildings[SawmillType] = append(c.Buildings[SawmillType], sawmill)
	return true
}

func CunstructMine(c *City) bool {
	//check cost
    mine := NewMine()
    cost := mine.GetCreationCost()

    for _, resource := range cost {
        //not a limitation
        if resource.Type == PollutionType {
            continue
        }

        if c.Resources[resource.Type] < resource.Amount {
            return false
        }
    }

    //apply cost, user can construct the CunstructMine
    
    for _, resource := range cost {
        if resource.Type == PollutionType {
            c.Resources[resource.Type] += resource.Amount
        }
        c.Resources[resource.Type] -= resource.Amount
    }
    
    // add Mine to city
    c.Buildings[MineType] = append(c.Buildings[MineType], mine)
    return true
}






