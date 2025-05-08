package models

var _ Building = (*WaterPump)(nil)

type WaterPump struct {
	BaseBuilding
}

func NewWaterPump() *WaterPump {
	return &WaterPump{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 0,
			Name:      "waterpump",
			Cost:      []Resource{},
			TickChange: []Resource{
				{Type: WaterType, Amount: 100},
				{Type: ElectricityType, Amount: -50},
				{Type: CarbonFootprintType, Amount: -5},
			},
		},
	}
}
