package models

import (
	"fmt"
	"math/rand"
	"time"
)

var _ Building = (*NuclearPlant)(nil)

// Initialize random seed (best placed in main/init function)
func init() {
	rand.Seed(time.Now().UnixNano())
}

type NuclearPlant struct {
	citizens   int
	cost       []Resource
	tickChange []Resource
}

func (plant *NuclearPlant) Catastrophe(c *City) {
	fmt.Println("💥 Nuclear meltdown! Catastrophic event in the city!")

	// Devastating effects (adjust values as needed)
	c.Resources[CitizensType] = int(float64(c.Resources[CitizensType]) * 0.1) // 90% population loss
	c.Resources[MoneyType] -= 500000                                          // Huge financial loss

	// Ensure PollutionType exists
	if _, exists := c.Resources[PollutionType]; !exists {
		c.Resources[PollutionType] = 0
	}
	c.Resources[PollutionType] += 100000 // Extreme pollution

	// Loop through the flat slice of BuildingWrappers to find the NuclearPlant
	for i, buildingWrapper := range c.Buildings {
		// Get the actual building from the BuildingWrapper
		building := buildingWrapper.GetBuilding()

		// Check if this is the NuclearPlant
		if nuclearPlant, ok := building.(*NuclearPlant); ok && nuclearPlant == plant {
			// Remove the building by slicing the array
			c.Buildings = append(c.Buildings[:i], c.Buildings[i+1:]...) // Slice the array to remove the building
			break
		}
	}
}


func NewNuclearPlant() *NuclearPlant {
	return &NuclearPlant{
		citizens: 0,
		cost: []Resource{
			{Type: MoneyType, Amount: 1000000},
			{Type: SteelType, Amount: 100000},
		},
		tickChange: []Resource{
			{Type: ElectricityType, Amount: 500},
		},
	}
}

func (plant *NuclearPlant) Tick() []Resource {
	if plant.GetCitizens() == 0 {
		return nil
	}

	// **1 in a million chance of catastrophe**
	if rand.Intn(1_000_000) == 0 {
		// We need a way to access City, maybe store a reference in NuclearPlant?
		fmt.Println("💥 Nuclear meltdown! Catastrophic event!")
		return nil
	}

	// Normal operation
	copiedResources := make([]Resource, len(plant.tickChange))
	for i, res := range plant.tickChange {
		copiedResources[i] = Resource{
			Type:   res.Type,
			Amount: res.Amount * plant.GetCitizens(),
		}
	}

	return copiedResources
}


func (plant *NuclearPlant) SetCitizens(newCitizens int, c *City) bool {
	change := newCitizens - plant.GetCitizens()
	cityPopulation := c.Resources[CitizensType]

	if change > 0 && cityPopulation < change {
		return false // Not enough citizens to assign
	}

	plant.citizens = newCitizens
	c.Resources[CitizensType] -= change // Handles both increase & decrease
	return true
}

func (plant *NuclearPlant) GetInfo() string {
	return fmt.Sprintf("Nuclear plant with %d citizens", plant.citizens)
}

func (plant *NuclearPlant) GetCreationCost() []Resource {
	return plant.cost
}

func (plant *NuclearPlant) GetCitizens() int {
	return plant.citizens
}
