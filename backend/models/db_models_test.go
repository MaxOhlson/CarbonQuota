package models_test

import (
	DBsetup "CarbonQuest/database/setup"
	"CarbonQuest/models"
	"testing"
)

func TestSaveAndLoadCity(t *testing.T) {

	db := DBsetup.GetInMemoryDB()
	err := DBsetup.SetupMigrations(db)

	world := models.NewWorld()
	// should give city 20000 money and 100 citizens
	city := world.AddCity("Arne")
	if !city.ConstructSawmill() {
		t.Fatalf("Failed to construct sawmill")
	}

	if err := models.SaveCity(city, db); err != nil {
		t.Fatalf("Failed to save city: %v", err)
	}

	loadedCity, err := models.LoadCity(db, "Arne")
	if err != nil {
		t.Fatalf("Failed to load city: %v", err)
	}

	if loadedCity.Username != city.Username {
		t.Errorf("Expected username %s, got %s", city.Username, loadedCity.Username)
	}

	if len(loadedCity.Buildings) == 0 {
		t.Errorf("Expected sawmill to be present, but it was not found")
	}

	if loadedCity.Resources[models.MoneyType] != city.Resources[models.MoneyType] {
		t.Errorf("Expected money %d, got %d", city.Resources[models.MoneyType], loadedCity.Resources[models.MoneyType])
	}
	if loadedCity.Resources[models.CitizensType] != city.Resources[models.CitizensType] {
		t.Errorf("Expected citizens %d, got %d", city.Resources[models.CitizensType], loadedCity.Resources[models.CitizensType])
	}
}