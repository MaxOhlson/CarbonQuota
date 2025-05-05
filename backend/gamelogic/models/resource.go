package models

// enums using iota
import (
	"errors"
	"fmt"
	"strings"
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
	CarbonFootprintType
	EnvironmentType
	CoalType
)

func (r ResourceType) String() string {
	return [...]string{
		"Oil", "Citizens", "Money", "Tree", "Steel", "Electricity",
		"Water", "Pollution", "CarbonFootprint", "Environment", "Coal",
	}[r]
}

var stringToResourceType = map[string]ResourceType{
	"oil":         OilType,
	"citizens":    CitizensType,
	"money":       MoneyType,
	"tree":        TreeType,
	"steel":       SteelType,
	"electricity": ElectricityType,
	"water":       WaterType,
	"pollution":   PollutionType,
	"carbonfootprint": CarbonFootprintType,
	"environment": EnvironmentType,
	"coal":        CoalType,
}

func ToResourceType(resourceString string) (ResourceType, error) {
	resourceString = strings.ToLower(resourceString)
	if val, ok := stringToResourceType[resourceString]; ok {
		return val, nil
	}
	fmt.Println("Resource string, trying to convert so resource type: ", resourceString)
	return -1, errors.New("not a valid resource: " + resourceString)
}

type Resource struct {
	Type   ResourceType
	Amount int
}
