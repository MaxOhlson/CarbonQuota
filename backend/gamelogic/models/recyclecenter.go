package models

var _ Building = (*RecycleCenter)(nil)

type RecycleCenter struct {
	BaseBuilding
}

func NewRecycleCenter() *RecycleCenter {
	return &RecycleCenter{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 0,
			Name:      "recyclecenter",
			Cost: []Resource{
				{Type: MoneyType, Amount: 10000},
				{Type: SteelType, Amount: 500},
				{Type: TreeType, Amount: 300},
				{Type: CoalType, Amount: 200},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: -500},
				{Type: TreeType, Amount: -50},
				{Type: CoalType, Amount: -2},
				{Type: SteelType, Amount: -2},
				{Type: CarbonFootprintType, Amount: -300},
			},
		},
	}
}