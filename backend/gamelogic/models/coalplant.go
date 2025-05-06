package models

var _ Building = (*CoalPlant)(nil)

type CoalPlant struct {
	BaseBuilding
}

func NewCoalPlant() *CoalPlant {
	return &CoalPlant{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 100,
			Name:      "coalplant",
			Cost:      []Resource{{Type: MoneyType, Amount: 10000}},
			TickChange: []Resource{
				{Type: CoalType, Amount: -2},
				{Type: ElectricityType, Amount: 200},
			},
		},
	}
}
