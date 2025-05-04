package models

import (
	"slices"
)

type JsonBuilding struct {
	Name     string `json:"name"`
	Citizens int    `json:"citizens"`
}

type Building interface {
	Tick() []Resource            // returns a change, ex; [(Tree, 10), (Electricity, -10)] //tick costed 10 electricity but produced 10 tree
	SetCitizens(int, *City) bool // if you have 20 citizens, set(10) returns 10, set(30) returns -10
	GetCitizens() int
	GetJsonBuilding() JsonBuilding
	GetCost() []Resource
	GetName() string
	GetTickChange() []Resource
	GetFootprint() int
}

var _ Building = (*BaseBuilding)(nil)

type BaseBuilding struct {
	Citizens   int
	Footprint  int
	Name       string
	Cost       []Resource
	TickChange []Resource
}

func (b *BaseBuilding) Tick() []Resource {
	// Factory not producing
	if b.Citizens == 0 {
		return nil
	}

	// Hard copy without changing the s.tickChange
	copiedResources := slices.Clone(b.TickChange)

	// Multiply each resource by the number of citizens
	for i := range copiedResources {
		copiedResources[i].Amount *= b.Citizens
	}

	return copiedResources
}

func (b *BaseBuilding) GetCitizens() int {
	return b.Citizens
}

func (b *BaseBuilding) SetCitizens(new int, c *City) bool {
	var change int = new - b.Citizens
	cityPopulation := c.Resources[CitizensType]
	c.Resources[PollutionType] += b.Footprint * change
	if cityPopulation < change {
		return false
	}

	b.Citizens = new
	c.Resources[CitizensType] -= change
	return true
}

func (b *BaseBuilding) GetJsonBuilding() JsonBuilding {
	return JsonBuilding{
		Name:     b.Name,
		Citizens: b.Citizens,
	}
}

func (b *BaseBuilding) GetCost() []Resource {
	return b.Cost
}

func (b *BaseBuilding) GetName() string {
	return b.Name
}

func (b *BaseBuilding) GetTickChange() []Resource {
	return b.TickChange
}

func (b *BaseBuilding) GetFootprint() int {
	return b.Footprint
}
// TODO: kolla om detta behövs

// type BuildingType int
//
// const (
// 	SawmillType BuildingType = iota
// 	MineType
// 	CoalplantType
// 	SolarFarmType
// 	WindTurbineType
// 	NuclearPlantType
// )
