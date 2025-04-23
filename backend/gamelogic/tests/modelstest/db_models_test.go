package models_test

import (
	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/gamelogic/models"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSaveAndLoadCity(t *testing.T) {

	db := DBsetup.InitInMemoryDatabase()

	world := models.NewWorld()

	// should give city 20000 money and 100 citizens
	city := world.AddCity("Arne")
	assert.True(t, city.ConstructBuilding("sawmill"))
	assert.NoError(t, city.SaveCity(db))


	loadedCity, err := models.LoadCity(db, "Arne")
	assert.NoError(t, err)
	assert.Equal(t, city.Username, loadedCity.Username)
	assert.Len(t, loadedCity.Buildings, 1)
	assert.Equal(t, "sawmill", loadedCity.Buildings[0].GetName())
	assert.Equal(t, city.Resources[models.MoneyType], loadedCity.Resources[models.MoneyType])
	assert.Equal(t, city.Resources[models.CitizensType], loadedCity.Resources[models.CitizensType])
}
