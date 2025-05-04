package models

var _ Building = (*CoalPlant)(nil)

type CoalPlant struct {
	BaseBuilding
}

func NewCoalPlant() *CoalPlant {
	return &CoalPlant{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 500,
			Name:      "coalplant",
			Cost:      []Resource{{Type: MoneyType, Amount: 100000}},
			TickChange: []Resource{
				{Type: CoalType, Amount: -10},
				{Type: ElectricityType, Amount: 200},
			},
		},
	}
}
