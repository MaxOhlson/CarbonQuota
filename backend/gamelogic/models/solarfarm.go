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
				{Type: MoneyType, Amount: 20000},
				{Type: SteelType, Amount: 1000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: 150},
				{Type: WaterType, Amount: -3},
			},
		},
	}
}
