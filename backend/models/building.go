package models

import (
	"encoding/json"
	"fmt"
)

type Building interface {
	Tick() []Resource            // returns a change, ex; [(Tree, 10), (Electricity, -10)] //tick costed 10 electricity but produced 10 tree
	SetCitizens(int, *City) bool //if you have 20 citizens, set(10) returns 10, set(30) returns -10
	GetInfo() string             // some nice print out of the building
	GetCreationCost() []Resource // One time cost, array of resource (Type, Amount)
	GetCitizens() int            //returns amount of assigned citizens
}

type BuildingType int

const (
	SawmillType BuildingType = iota
	MineType
	CoalplantType
	SolarFarmType
	WindTurbineType
	NuclearPlantType
)

// To string method for a BuildingType
func (r BuildingType) String() string {
	if int(r) >= len([]string{"Sawmill", "Mine", "Coalplant", "Solar Farm", "Wind Turbine", "Nuclear Plant"}) {
		return "Unknown BuildingType"
	}
	return [...]string{"Sawmill", "Mine", "Coalplant", "Solar Farm", "Wind Turbine", "Nuclear Plant"}[r]
}

type BuildingWrapper struct {
	Type         BuildingType  `json:"type"`
	Sawmill      *Sawmill      `json:"sawmill,omitempty"`
	Mine         *Mine         `json:"mine,omitempty"`
	CoalPlant    *CoalPlant    `json:"coal_plant,omitempty"`
	NuclearPlant *NuclearPlant `json:"nuclear_plant,omitempty"`
	SolarFarm    *SolarFarm    `json:"solar_farm,omitempty"`
	WindTurbine  *WindTurbine  `json:"wind_turbine,omitempty"`
}

// TODO: kolla på om detta verkligen behövs

func (bw *BuildingWrapper) UnmarshalJSON(data []byte) error {
	var temp struct {
		Type         BuildingType  `json:"type"`
		Sawmill      *Sawmill      `json:"sawmill,omitempty"`
		Mine         *Mine         `json:"mine,omitempty"`
		CoalPlant    *CoalPlant    `json:"coal_plant,omitempty"`
		NuclearPlant *NuclearPlant `json:"nuclear_plant,omitempty"`
		SolarFarm    *SolarFarm    `json:"solar_farm,omitempty"`
		WindTurbine  *WindTurbine  `json:"wind_turbine,omitempty"`
	}

	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	bw.Type = temp.Type
	switch bw.Type {
	case SawmillType:
		bw.Sawmill = temp.Sawmill
	case MineType:
		bw.Mine = temp.Mine
	case CoalplantType:
		bw.CoalPlant = temp.CoalPlant
	case NuclearPlantType:
		bw.NuclearPlant = temp.NuclearPlant
	case SolarFarmType:
		bw.SolarFarm = temp.SolarFarm
	case WindTurbineType:
		bw.WindTurbine = temp.WindTurbine
	default:
		return fmt.Errorf("unknown building type: %v", bw.Type)
	}
	return nil
}

// MarshalJSON for BuildingWrapper - Serialize into the correct building type
func (bw *BuildingWrapper) MarshalJSON() ([]byte, error) {
	var temp struct {
		Type         BuildingType  `json:"type"`
		Sawmill      *Sawmill      `json:"sawmill,omitempty"`
		Mine         *Mine         `json:"mine,omitempty"`
		CoalPlant    *CoalPlant    `json:"coal_plant,omitempty"`
		NuclearPlant *NuclearPlant `json:"nuclear_plant,omitempty"`
		SolarFarm    *SolarFarm    `json:"solar_farm,omitempty"`
		WindTurbine  *WindTurbine  `json:"wind_turbine,omitempty"`
	}

	temp.Type = bw.Type
	switch bw.Type {
	case SawmillType:
		temp.Sawmill = bw.Sawmill
	case MineType:
		temp.Mine = bw.Mine
	case CoalplantType:
		temp.CoalPlant = bw.CoalPlant
	case NuclearPlantType:
		temp.NuclearPlant = bw.NuclearPlant
	case SolarFarmType:
		temp.SolarFarm = bw.SolarFarm
	case WindTurbineType:
		temp.WindTurbine = bw.WindTurbine
	default:
		return nil, fmt.Errorf("unknown building type: %v", bw.Type)
	}

	return json.Marshal(temp)
}

// Method to get the building as Building interface
func (bw *BuildingWrapper) GetBuilding() Building {
	switch bw.Type {
	case SawmillType:
		return bw.Sawmill
	case MineType:
		return bw.Mine
	case CoalplantType:
		return bw.CoalPlant
	case SolarFarmType:
		return bw.SolarFarm
	case WindTurbineType:
		return bw.WindTurbine
	case NuclearPlantType:
		return bw.NuclearPlant
	}
	return nil
}
