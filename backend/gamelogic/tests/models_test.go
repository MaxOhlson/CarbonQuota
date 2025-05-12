package models_test

import (
	"CarbonQuest/gamelogic/models"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestResourceCreation(t *testing.T) {
	r := models.Resource{Type: models.OilType, Amount: 100}
	assert.Equal(t, r.Type, models.OilType)
	assert.Equal(t, 100, r.Amount)
}

func TestResourceTypeString(t *testing.T) {
	assert.Equal(t, "Oil", models.OilType.String())
	assert.Equal(t, "Water", models.WaterType.String())
}

//
// func TestWorldInit(t *testing.T) {
// 	// We build a World
// 	world := models.NewWorld()
//
// 	// We add Arne
// 	c := world.AddCity("Arne")
// 	assert.Len(t, world.Cities, 1)
// 	assert.NotEqual(t, 0, len(c.Resources), "Starting resources was not created")
//
// 	// Arne can immedietely build a sawmill
// 	arneMoneyBeforeBuy := c.Resources[models.MoneyType]
// 	assert.True(t, c.ConstructBuilding("sawmill"))
// 	arneMoney := c.Resources[models.MoneyType]
// 	assert.Equal(t, arneMoney, arneMoneyBeforeBuy-(c.Buildings[0].GetCost()[0].Amount))
//
// 	startingCitizens := c.Resources[models.CitizensType]
// 	assert.True(t, c.Buildings[0].SetCitizens(40, c))
//
// 	// check that city now has 60 citizens
// 	assert.Equal(t, startingCitizens - 40, c.Resources[models.CitizensType], "added citizens to sawmill, which wasnt reflected in the city")
//
// 	// Run one tick to later make sure it changes
// 	world.Tick()
//
// 	assert.True(t, c.Buildings[0].SetCitizens(0, c))
//
// 	// check that turning of sawmill gave back citizens
// 	assert.Equal(t, 0, c.Buildings[0].GetCitizens(), "Sawmill was not closed")
//
// 	assert.Equal(t, startingCitizens, c.Resources[models.CitizensType], "Decrease of citizens to sawmill did not reflect in city")
//
// 	status := world.GetStatus("Arne")
//
// 	assert.Equal(t, 40*c.Buildings[0].GetTickChange()[0].Amount, status.PrivateResources["Tree"], world.GetStatus("Arne"))
//
// 	// TODO: testa fler grejer i get status
// }
