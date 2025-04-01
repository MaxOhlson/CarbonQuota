package models

import (
	"fmt"
)

var _ Building = (*WindTurbine)(nil)

type WindTurbine struct {
	citizens   int
	cost       []Resource
	tickChange []Resource
}

func NewWindTurbine() *WindTurbine {
	return &WindTurbine{
		citizens: 0,
		cost: []Resource{
			{Type: MoneyType, Amount: 90000},
			{Type: MoneyType, Amount: 20000},
		},
		tickChange: []Resource{
			{Type: ElectricityType, Amount: 100},
		},
	}
}

func (turbine *WindTurbine) Tick() []Resource {
	if turbine.GetCitizens() == 0 {
		return nil
	}

	copiedResources := append([]Resource{}, turbine.tickChange...)

	for i := range copiedResources {
		copiedResources[i].Amount *= turbine.GetCitizens()
	}

	return copiedResources
}

func (turbine *WindTurbine) SetCitizens(new int, c *City) bool {
	change := new - turbine.GetCitizens()
	cityPopulation := c.Resources[CitizensType]

	if cityPopulation < change {
		return false
	}

	turbine.citizens = new
	c.Resources[CitizensType] -= change
	return true
}

func (turbine *WindTurbine) GetInfo() string {
	return fmt.Sprintf("Wind turbine with %d citizens", turbine.citizens)
}

func (turbine *WindTurbine) GetCreationCost() []Resource {
	return turbine.cost
}

func (turbine *WindTurbine) GetCitizens() int {
	return turbine.citizens
}