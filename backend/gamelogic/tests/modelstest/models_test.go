package models_test

import (
	"CarbonQuest/gamelogic/models"
	"fmt"
	"testing"
)


func TestResourceCreation(t *testing.T) {
	r := models.Resource{Type: models.OilType, Amount: 100}

	if r.Type != models.OilType {
		t.Errorf("Expected resource type Oil, got %v", r.Type)
	}

	if r.Amount != 100 {
		t.Errorf("Expected amount 100, got %d", r.Amount)
	}

}

func TestResourceTypeString(t *testing.T) {
	if models.OilType.String() != "Oil" {
		t.Errorf("Expected 'Oil', got %s", models.OilType.String())
	}
	if models.WaterType.String() != "Water" {
		t.Errorf("Expected 'Water', got %s", models.WaterType.String())
	}
}



func TestWorldInit(t *testing.T) {
	// We build a World
	world := models.NewWorld()

	// We add Arne
	var c = world.AddCity("Arne");
	if len(world.Cities) != 1 {
		t.Errorf("Expected Arne(User) to have been added")
	}
	if len(c.Resources) == 0 {
		t.Errorf("Resources created")
	}

	// Arne can immedietely build a sawmill
	r := c.ConstructBuilding("sawmill")
	if r == false {
		t.Errorf("City was not constructed right, could not build Sawmill from start")
	}
	arneMoney := c.Resources[models.MoneyType]
	if arneMoney != 10000 {
		t.Errorf("Building did not remove right amount of money, should have 10k, (20k-10k)")
	}

	world.Tick()
	world.Tick()
	world.Tick() // + 200 * 3  = 600
	
	c.Buildings[0].SetCitizens(40, c)
	
	//check that city now has 60 citizens
	if c.Resources[models.CitizensType] != 60 {
		t.Errorf("Addition of citizens to sawmill did not reflect in city")
	}
	
	fmt.Printf("before first expected decrease %d \n", c.Resources[models.ElectricityType])

	world.Tick()
	world.Tick()
	world.Tick()
	world.Tick()

	c.Buildings[0].SetCitizens(0, c)
	// check that turning of sawmill gave back citizens
	// if c.Buildings[0].GetCitizens() != 0 {
	// 	t.Errorf("Sawmill was not closed")
	// }

	if c.Resources[models.CitizensType] != 100 {
		t.Errorf("Decrease of citizens to sawmill did not reflect in city")
	}

	world.GetStatus("Arne")


	

}
