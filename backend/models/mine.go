package models

import (
	"fmt"
)

// To be sure the interface is implemented correctly
var _ Building = (*Mine)(nil)

type Mine struct {
	citizens   int
	cost       []Resource
	tickChange []Resource
}

func NewMine() *Mine {
	return &Mine{
		citizens: 0, // Default to 0 citizens
		cost: []Resource{
			{Type: MoneyType, Amount: 50000},
		},
		tickChange: []Resource{
			{Type: TreeType, Amount: -10},
			{Type: SteelType, Amount: 10},
			{Type: ElectricityType, Amount: -20},
			{Type: CoalType, Amount: 5},
		},
	}
}

func (s *Mine) Tick() []Resource {
	// Factory not producing
	if s.GetCitizens() == 0 {
		return nil
	}

	// Hard copy without changing s.tickChange
	copiedResources := append([]Resource{}, s.tickChange...)

	// Multiply each resource by the number of citizens
	for i := range copiedResources {
		copiedResources[i].Amount *= s.GetCitizens()
	}

	return copiedResources
}

func (s *Mine) SetCitizens(new int, c *City) bool {
	var change int = s.GetCitizens() - new
	cityPopulation := c.Resources[CitizensType]
	c.Resources[PollutionType] += 50 * change
	if cityPopulation < change {
		return false
	}
	
	s.citizens = new
	c.Resources[CitizensType] -= change;
	return true
}

func (s *Mine) GetInfo() string {
	return fmt.Sprintf("Mine with %d citizens", s.citizens)
}

func (s *Mine) GetCreationCost() []Resource {
	return s.cost
}

func (s *Mine) GetCitizens() int {
	return s.citizens
}