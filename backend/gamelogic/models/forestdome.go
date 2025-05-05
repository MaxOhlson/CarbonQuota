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
				{Type: SteelType, Amount: 500},
				{Type: TreeType, Amount: 30000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: -50},
				{Type: TreeType, Amount: 100},
				{Type: CoalType, Amount: 5},
				{Type: CarbonFootprintType, Amount: -1000},
			},
		},
	}
}
