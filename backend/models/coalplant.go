package models

import (
	"fmt"
)

var _ Building = (*Sawmill)(nil)


type Coalplant struct {
	citizens int
	cost []Resource
	tickChange []Resource
}

func NewCoalPlant() *Coalplant {
	return &Coalplant{
		citizens: 0, // Default to 0 citizens
		cost: []Resource{
		{Type: MoneyType, Amount: 100000},
		},
		tickChange: []Resource{
		{Type: CoalType, Amount: -10},
		{Type: ElectricityType, Amount: 100},
		},
	}
}
   
func (plant *Coalplant) Tick() []Resource  {
	//Factory not producing
	if plant.GetCitizens() == 0 {
		return nil 
	}

	//Hard copy without changing the s.tickChange
	copiedResources := append([]Resource{}, plant.tickChange...)

	// Multiply each resource by the number of citizens
	for i := range copiedResources {
		copiedResources[i].Amount *= plant.GetCitizens()
	}

	return copiedResources
}

func (plant *Coalplant) SetCitizens(new int, c *City) bool {
	var change int = new - plant.GetCitizens()
	cityPopulation := c.Resources[CitizensType]
	c.Resources[PollutionType] += 500 * change
	if cityPopulation < change {
		return false
	}
	
	plant.citizens = new
	c.Resources[CitizensType] -= change;
	return true
}

// some nice print out of the building
func (plant *Coalplant) GetInfo() string  {
	return fmt.Sprintf("Coalplant with %d citizens", plant.citizens);
}
// One time cost, array of resource (Type, Amount)      
func (plant *Coalplant) GetCreationCost() []Resource  {
	return plant.cost;
}

func (plant *Coalplant) GetCitizens() int  {
	return plant.citizens
}