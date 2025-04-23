package models_test

import (
	"fmt"
	"testing"

	"CarbonQuest/gamelogic/models"
	"github.com/stretchr/testify/assert"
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
	c := world.AddCity("Arne")
	if len(world.Cities) != 1 {
		t.Errorf("Expected Arne(User) to have been added")
	}

	assert.NotEqual(t, 0, len(c.Resources), "Starting resources was not created")

	// Arne can immedietely build a sawmill
	arneMoneyBeforeBuy := c.Resources[models.MoneyType]
	r := c.ConstructBuilding("sawmill")
	if r == false {
		t.Errorf("City was not constructed right, could not build Sawmill from start")
	}
	arneMoney := c.Resources[models.MoneyType]

	t.Logf("GetCost: %v", c.Buildings[0].GetCost())
	assert.Equal(t, arneMoney, arneMoneyBeforeBuy-(c.Buildings[0].GetCost()[0].Amount), "money before and after buying sawmill doens't match, should be beforeMoney-cost = afterMoney")

	c.Buildings[0].SetCitizens(40, c)

	// check that city now has 60 citizens
	assert.Equal(t, 60, c.Resources[models.CitizensType], "added citizens to sawmill, which wasnt reflected in the city")

	fmt.Printf("before first expected decrease %d \n", c.Resources[models.ElectricityType])

	// Run one tick to later make sure it changes
	world.Tick()

	c.Buildings[0].SetCitizens(0, c)
	// check that turning of sawmill gave back citizens
	assert.Equal(t, 0, c.Buildings[0].GetCitizens(), "Sawmill was not closed")

	assert.Equal(t, 100, c.Resources[models.CitizensType], "Decrease of citizens to sawmill did not reflect in city")

	status := world.GetStatus("Arne")

	assert.Equal(t, 40*c.Buildings[0].GetTickChange()[0].Amount, status.PrivateResources["Tree"], world.GetStatus("Arne"))
	// TODO: testa fler grejer i get status
}
