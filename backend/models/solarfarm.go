package models

import (
	"fmt"
)

var _ Building = (*SolarFarm)(nil)

type SolarFarm struct {
	citizens   int
	cost       []Resource
	tickChange []Resource
}

func NewSolarFarm() *SolarFarm {
	return &SolarFarm{
		citizens: 0,
		cost: []Resource{
			{Type: MoneyType, Amount: 200000},
			{Type: SteelType, Amount: 10000},
		},
		tickChange: []Resource{
			{Type: ElectricityType, Amount: 200},
		},
	}
}

func (farm *SolarFarm) Tick() []Resource {
	if farm.GetCitizens() == 0 {
		return nil
	}

	copiedResources := append([]Resource{}, farm.tickChange...)

	for i := range copiedResources {
		copiedResources[i].Amount *= farm.GetCitizens()
	}

	return copiedResources
}

func (farm *SolarFarm) SetCitizens(new int, c *City) bool {
	change := new - farm.GetCitizens()
	cityPopulation := c.Resources[CitizensType]

	if cityPopulation < change {
		return false
	}

	farm.citizens = new
	c.Resources[CitizensType] -= change
	return true
}

func (farm *SolarFarm) GetInfo() string {
	return fmt.Sprintf("Solar farm with %d citizens", farm.citizens)
}

func (farm *SolarFarm) GetCreationCost() []Resource {
	return farm.cost
}

func (farm *SolarFarm) GetCitizens() int {
	return farm.citizens
}
