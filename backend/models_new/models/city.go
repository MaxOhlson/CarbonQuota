package models

type City struct {
	username  string
	Buildings map[BuildingType][]Building
	Resources map[ResourceType]int
	electricityTickGeneration int
}

func NewCity(username string) *City {
	return &City{
		username:  username,
		Buildings: make(map[BuildingType][]Building),
		Resources: map[ResourceType]int{
			MoneyType:    20000,
			CitizensType: 100,
		},
		electricityTickGeneration: 200,
	}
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
	c.Resources[ElectricityType] += c.electricityTickGeneration;	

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



