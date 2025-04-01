package models

import (
	"fmt"
)

var _ Building = (*Sawmill)(nil)


type Sawmill struct {
	citizens int
	cost []Resource
	tickChange []Resource
}

func NewSawmill() *Sawmill {
	return &Sawmill{
		citizens: 0, // Default to 0 citizens
		cost: []Resource{
		{Type: MoneyType, Amount: 10000},
		},
		tickChange: []Resource{
		{Type: TreeType, Amount: 10},
		{Type: ElectricityType, Amount: -10},
		},
	}
}

 // returns a change, ex; [(Tree, 10), (Electricity, -10)] //tick costed 10 electricity but produced 10 tree    
func (s *Sawmill) Tick() []Resource  {
	//Factory not producing
	if s.GetCitizens() == 0 {
		return nil 
	}

	//Hard copy without changing the s.tickChange
	copiedResources := append([]Resource{}, s.tickChange...)

	// Multiply each resource by the number of citizens
	for i := range copiedResources {
		copiedResources[i].Amount *= s.GetCitizens()
	}

	return copiedResources
}

func (s *Sawmill) SetCitizens(new int, c *City) bool {
	var change int = new - s.GetCitizens()
	cityPopulation := c.Resources[CitizensType]
	c.Resources[PollutionType] += 10 * change
	if cityPopulation < change {
		return false
	}
	
	s.citizens = new
	c.Resources[CitizensType] -= change;
	return true
}

// some nice print out of the building
func (s *Sawmill) GetInfo() string  {
	return fmt.Sprintf("Sawmill with %d citizens", s.citizens);
}
// One time cost, array of resource (Type, Amount)      
func (s *Sawmill) GetCreationCost() []Resource  {
	return s.cost;
}

func (s *Sawmill) GetCitizens() int  {
	return s.citizens
}