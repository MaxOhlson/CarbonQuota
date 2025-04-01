package models

import (
	"testing"
)


func TestResourceCreation(t *testing.T) {
	r := Resource{Type: OilType, Amount: 100}

	if r.Type != OilType {
		t.Errorf("Expected resource type Oil, got %v", r.Type)
	}

	if r.Amount != 100 {
		t.Errorf("Expected amount 100, got %d", r.Amount)
	}

}

func TestResourceTypeString(t *testing.T) {
	if OilType.String() != "Oil" {
		t.Errorf("Expected 'Oil', got %s", OilType.String())
	}
	if WaterType.String() != "Water" {
		t.Errorf("Expected 'Water', got %s", WaterType.String())
	}
}



func TestWorldInit(t *testing.T) {
	// We build a World
	world := NewWorld()

	// We add Arne
	var c = AddCity(world, "Arne");
	if len(world.cities) != 1 {
		t.Errorf("Expected Arne(User) to have been added")
	}
	if len(c.Resources) == 0 {
		t.Errorf("Resources created")
	}

	// Arne can immedietely build a sawmill
	r := ConstructSawmill(c)
	if r == false {
		t.Errorf("City was not constructed right, could not build Sawmill from start")
	}
	arneMoney := c.Resources[MoneyType]
	if arneMoney != 10000 {
		t.Errorf("Building did not remove right amount of money, should have 10k, (20k-10k)")
	}

	Tick(world)
	Tick(world)
	Tick(world) // + 200 * 3  = 600
	c.Buildings[SawmillType][0].SetCitizens(40, c)

	//check that city now has 60 citizens
	if c.Resources[CitizensType] != 60 {
		t.Errorf("Addition of citizens to sawmill did not reflect in city")
	}
	
	Tick(world) // (600) + 200 - 400 = 400
	if c.Resources[ElectricityType] != 400 {
		t.Errorf("Electricity was not generated/used correctly")
	}

	Tick(world) // (400) + (2)200 - (2)400 = 200
	if c.Resources[ElectricityType] != 200 {
		t.Errorf("Electricity was not generated/used correctly")
	}

	Tick(world) // (200) + (3)200 - (3)400 = 0
	if c.Resources[ElectricityType] != 0 {
		t.Errorf("Electricity was not generated/used correctly")
	}
	
	Tick(world)
	// (0) + 200 - 400 < 0 so sawmill will be closed, only 200 will be given 
	if c.Resources[ElectricityType] != 200 {
		t.Errorf("Electricity was not generated/used correctly")
	}
	if c.Buildings[SawmillType][0].GetCitizens() != 0 {
		t.Errorf("Sawmill was not closed")
	}

	// check that turning of sawmill gave back citizens
	if c.Resources[CitizensType] != 100 {
		t.Errorf("Decrease of citizens to sawmill did not reflect in city")
	}

	


}