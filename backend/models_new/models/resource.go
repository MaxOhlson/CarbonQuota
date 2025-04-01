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
)

func (r ResourceType) String() string {
	return [...]string{"Oil", "Citizens", "Money", "Tree", "Steel", "Electricity", "Water"}[r]
}

type Resource struct {
	Type   ResourceType
	Amount int
}




