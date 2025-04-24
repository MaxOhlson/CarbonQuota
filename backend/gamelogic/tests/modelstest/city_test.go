package models_test

import (
	"CarbonQuest/gamelogic/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCityStandard(t *testing.T){
	c := models.NewCityStandard("hejsan123")
	assert.NotNil(t, c)
	assert.Equal(t, "hejsan123", c.Username)
	assert.NotNil(t, c.Resources)
	assert.NotNil(t, c.Buildings)
}

func TestNewCity(t *testing.T) {
	c := models.NewCity("Test name", 20000, 100, 200)
	assert.Equal(t, "Test name", c.Username)
	assert.Equal(t, 20000, c.Resources[models.MoneyType])
	assert.Equal(t, 100, c.Resources[models.CitizensType])
	assert.Equal(t, 200, c.ElectricityTickGeneration)
	assert.Len(t, c.Buildings, 0)
}

func TestCanApplyChanges(t *testing.T){
	c := models.NewCityStandard("Test name")

	bigNegativeChange := models.Resource{
		Type: 		models.TreeType,
		Amount: 	-10000,
	}

	smallNegativeChange := models.Resource{
		Type: 		models.MoneyType,
		Amount: 	-10,
	}

	smallPositiveChange := models.Resource{
		Type: 		models.TreeType,
		Amount: 	10,
	}

	bigPositiveChange := models.Resource{
		Type: 		models.TreeType,
		Amount: 	10000,
	}

	assert.False(t, c.CanApplyChanges([]models.Resource{bigNegativeChange}))
	assert.True(t, c.CanApplyChanges([]models.Resource{bigPositiveChange}))
	assert.True(t, c.CanApplyChanges([]models.Resource{smallNegativeChange}))
	assert.True(t, c.CanApplyChanges([]models.Resource{smallPositiveChange}))
}

func TestConstructBuilding(t *testing.T){
	c1 := models.NewCityStandard("Test Name")
	startingMoney := c1.Resources[models.MoneyType]
	assert.True(t, c1.ConstructBuilding("sawmill"))
	assert.Len(t, c1.Buildings, 1)
	building := c1.Buildings[0]
	assert.Equal(t, "sawmill", building.GetName())
	assert.Equal(t, startingMoney - building.GetCost()[0].Amount, c1.Resources[models.MoneyType]) // kollar så att den har dragit rätt pengar 

	c2 := models.NewCity("tester", 1, 1, 1)
	assert.False(t, c2.ConstructBuilding("sawmill"))
	assert.Len(t, c2.Buildings, 0)
	assert.Equal(t, 1, c2.Resources[models.MoneyType])
}

func TestTickCity(t *testing.T){
	c1 := models.NewCityStandard("city 1")
	assert.True(t, c1.ConstructBuilding("sawmill"))
	assert.True(t, c1.Buildings[0].SetCitizens(15, c1))


	c1.TickCity()
	c2 := models.NewCityStandard("city 2")

	building := c1.Buildings[0]
	tickChange := building.GetTickChange()

	for _, r := range tickChange {
		expected := c2.Resources[r.Type] + r.Amount * 15
		if r.Type == models.ElectricityType {
			expected += c2.ElectricityTickGeneration
		}
		assert.Equal(t, expected, c1.Resources[r.Type])
	}
}
