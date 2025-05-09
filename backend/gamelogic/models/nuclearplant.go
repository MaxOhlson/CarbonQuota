package models

var _ Building = (*NuclearPlant)(nil)

type NuclearPlant struct {
	BaseBuilding
}

// TODO: fix nuclear catastrophe

// func (plant *NuclearPlant) Catastrophe(c *City) {
// 	fmt.Println("💥 Nuclear meltdown! Catastrophic event in the city!")
//
// 	// Devastating effects (adjust values as needed)
// 	c.Resources[CitizensType] = int(float64(c.Resources[CitizensType]) * 0.1) // 90% population loss
// 	c.Resources[MoneyType] -= 500000                                          // Huge financial loss
//
// 	// Ensure PollutionType exists
// 	if _, exists := c.Resources[PollutionType]; !exists {
// 		c.Resources[PollutionType] = 0
// 	}
// 	c.Resources[PollutionType] += 100000 // Extreme pollution
//
// 	// Loop through the flat slice of BuildingWrappers to find the NuclearPlant
// 	for i, buildingWrapper := range c.Buildings {
// 		// Get the actual building from the BuildingWrapper
// 		building := buildingWrapper.GetBuilding()
//
// 		// Check if this is the NuclearPlant
// 		if nuclearPlant, ok := building.(*NuclearPlant); ok && nuclearPlant == plant {
// 			// Remove the building by slicing the array
// 			c.Buildings = append(c.Buildings[:i], c.Buildings[i+1:]...) // Slice the array to remove the building
// 			break
// 		}
// 	}
// }

func NewNuclearPlant() *NuclearPlant {
	return &NuclearPlant{
		BaseBuilding: BaseBuilding{
			Citizens:  0,
			Footprint: 10,
			Name:      "nuclearplant",
			Cost: []Resource{
				{Type: MoneyType, Amount: 1000000},
				{Type: SteelType, Amount: 100000},
			},
			TickChange: []Resource{
				{Type: ElectricityType, Amount: 250},
				{Type: CoalType, Amount: 300},
				{Type: WaterType, Amount: -10},
			},
		},
	}
}
