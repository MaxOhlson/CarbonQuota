package models
// enums using iota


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
	return [...]string{"Oil", "Citizens", "Money", "Tree", "Steel", "Electricity",
					 "Water", "Pollution", "Environment", "Coal"}[r]
}

type Resource struct {
	Type   ResourceType
	Amount int
}




