package models


var _ Building = (*Sawmill)(nil)


type Sawmill struct {
	BaseBuilding
}

func NewSawmill() *Sawmill {
	return &Sawmill{
		BaseBuilding: BaseBuilding{
			Citizens: 0,
			Footprint: 10,
			Name: "sawmill",
			Cost: []Resource{ {Type: MoneyType, Amount: 10000} },
			TickChange: []Resource{
				{Type: TreeType, Amount: 10},
				{Type: ElectricityType, Amount: -20},
			},
		},
	}
}
