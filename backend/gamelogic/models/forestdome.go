package models

var _ Building = (*ForestDome)(nil)

type ForestDome struct {
	BaseBuilding
}

func NewForestDome() *ForestDome {
	return &ForestDome{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 0,
			Name:      "forestdome",
			Cost: []Resource{
				{Type: MoneyType, Amount: 5000},
				{Type: SteelType, Amount: 50},
				{Type: TreeType, Amount: 3000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: -50},
				{Type: TreeType, Amount: -10},
				{Type: CoalType, Amount: -1},
				{Type: CarbonFootprintType, Amount: -200},
			},
		},
	}
}
