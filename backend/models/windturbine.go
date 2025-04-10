package models

import (
	"fmt"
)

var _ Building = (*WindTurbine)(nil)

type WindTurbine struct {
	BaseBuilding
}


func NewWindTurbine() *WindTurbine {
	return &WindTurbine{
		BaseBuilding: BaseBuilding{
			Citizens: 0,
			Footprint: 0,
			Name: "windturbine",
			Cost: []Resource{
				{Type: MoneyType, Amount: 90000},
				{Type: MoneyType, Amount: 20000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: 100},
			},
		},
	}
}
