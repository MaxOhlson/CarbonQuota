package models

var _ Building = (*Mine)(nil)

type Mine struct {
	BaseBuilding
}

func NewMine() *Mine {
	return &Mine{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 50,
			Name:      "mine",
			Cost:      []Resource{{Type: MoneyType, Amount: 15000}},
			TickChange: []Resource{
				{Type: TreeType, Amount: -10},
				{Type: SteelType, Amount: 10},
				{Type: ElectricityType, Amount: -40},
				{Type: CoalType, Amount: 5},
			},
		},
	}
}
