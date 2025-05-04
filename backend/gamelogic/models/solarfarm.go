package models

var _ Building = (*SolarFarm)(nil)

type SolarFarm struct {
	BaseBuilding
}

func NewSolarFarm() *SolarFarm {
	return &SolarFarm{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 0,
			Name:      "solarfarm",
			Cost: []Resource{
				{Type: MoneyType, Amount: 200000},
				{Type: SteelType, Amount: 10000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: 100},
			},
		},
	}
}
