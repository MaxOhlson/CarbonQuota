package models

// enums using iota
import (
	"errors"
)

type ResourceType int

const (
	OilType ResourceType = iota
	CitizensType
	MoneyType
	TreeType
	SteelType
	ElectricityType
	WaterType
	PollutionType
	EnvironmentType
	CoalType
)

func (r ResourceType) String() string {
	return [...]string{
		"Oil", "Citizens", "Money", "Tree", "Steel", "Electricity",
		"Water", "Pollution", "Environment", "Coal",
	}[r]
}

var stringToResourceType = map[string]ResourceType{
	"Oil":         OilType,
	"Citizens":    CitizensType,
	"Money":       MoneyType,
	"Tree":        TreeType,
	"Steel":       SteelType,
	"Electricity": ElectricityType,
	"Water":       WaterType,
	"Pollution":   PollutionType,
	"Environment": EnvironmentType,
	"Coal":        CoalType,
}

func ToResourceType(resourceString string) (ResourceType, error) {
	if val, ok := stringToResourceType[resourceString]; ok {
		return val, nil
	}
	return -1, errors.New("not a valid resource")
}

type Resource struct {
	Type   ResourceType
	Amount int
}
