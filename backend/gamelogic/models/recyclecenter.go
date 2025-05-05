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
				{Type: SteelType, Amount: 5000},
				{Type: TreeType, Amount: 3000},
				{Type: CoalType, Amount: 2000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: -500},
				{Type: TreeType, Amount: 100},
				{Type: CoalType, Amount: 20},
				{Type: SteelType, Amount: 20},
				{Type: CarbonFootprintType, Amount: -2000},
			},
		},
	}
}