package models

import (
	"CarbonQuest/database"
	"testing"
)

func TestSaveAndLoadCity(t *testing.T) {

	// Init database
	db := database.InitDatabase(true) 

	world := NewWorld()
	// should give city 20000 money and 100 citizens
	city := AddCity(world, "Arne")
	if !ConstructSawmill(city) {
		t.Fatalf("Failed to construct sawmill")
	}

	if err := SaveCity(city, db); err != nil {
		t.Fatalf("Failed to save city: %v", err)
	}

	loadedCity, err := LoadCity(db, "Arne")
	if err != nil {
		t.Fatalf("Failed to load city: %v", err)
	}

	if loadedCity.Username != city.Username {
		t.Errorf("Expected username %s, got %s", city.Username, loadedCity.Username)
	}

	if len(loadedCity.Buildings[SawmillType]) == 0 {
		t.Errorf("Expected sawmill to be present, but it was not found")
	}

	if loadedCity.Resources[MoneyType] != city.Resources[MoneyType] {
		t.Errorf("Expected money %d, got %d", city.Resources[MoneyType], loadedCity.Resources[MoneyType])
	}
	if loadedCity.Resources[CitizensType] != city.Resources[CitizensType] {
		t.Errorf("Expected citizens %d, got %d", city.Resources[CitizensType], loadedCity.Resources[CitizensType])
	}
}