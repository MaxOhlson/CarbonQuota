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
	c:= models.NewCity("Test name", 20000, 100, 200)
	assert.Equal(t, "Test name", c.Username)
	assert.Equal(t, 20000, c.Resources[models.MoneyType])
	assert.Equal(t, 100, c.Resources[models.CitizensType])
	assert.Equal(t, 200, c.ElectricityTickGeneration)
	assert.Equal(t, 0, len(c.Buildings))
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
	assert.True(t, c1.ConstructBuilding("sawmill"))
	assert.Len(t, c1.Buildings, 1)
	building := c1.Buildings[0]
	assert.Equal(t, "sawmill", building.GetName())
		assert.Equal(t, 10000, c1.Resources[models.MoneyType]) // kollar så att den har dragit rätt pengar (20000 - 10000)

	c2 := models.NewCity("tester", 1, 1, 1)
	assert.False(t, c2.ConstructBuilding("sawmill"))
	assert.Len(t, c2.Buildings, 0)
	assert.Equal(t, 1, c2.Resources[models.MoneyType])
}

func TestTickCity(t *testing.T){
	c:= models.NewCityStandard("Test Name")
	assert.True(t, c.ConstructBuilding("sawmill"))
	assert.True(t, c.Buildings[0].SetCitizens(15, c))

	c.TickCity()

	assert.Equal(t, 150, c.Resources[models.TreeType]) // 15*10 from sawmill
	assert.Equal(t, 10000, c.Resources[models.MoneyType]) // 20000 - 10000
	assert.Equal(t, 250, c.Resources[models.ElectricityType]) // 400 - 150
}
