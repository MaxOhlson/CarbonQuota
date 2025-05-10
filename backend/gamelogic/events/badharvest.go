package events

import (
	"CarbonQuest/gamelogic/models"
	"fmt"
)
//The ammount to give everyone

//TODO: Maybe a festival should cost money?

// mineralVein är ett konkret Event som ger extra pengar lokalt
type badHarvest struct{}

// NewMineralVein returnerar en instans av mineralVein som Event
func NewBadHarvest() Event {
	return &badHarvest{}
}

func (b *badHarvest) isGlobalEvent() bool {
	return true
}

func (b *badHarvest) getOddsLocal(c *models.City) int {
	return 0
}

func (b *badHarvest) getOddsGlobal(w *models.World) int {
	globalWater := w.GlobalLimitedResources[models.WaterType]
	//Loopa igenom varje stad, addera 10 000 för varje stad, om det är >= globalWater så händer det, annars inte
	nrCities := len(w.Cities)
    waterNeeded := nrCities * 10000
	if waterNeeded < globalWater{
		return 10
	}
	return 0

}

func (b *badHarvest) applyEventLocal(c *models.City) {
	// Ingen lokal effekt
}

func (b *badHarvest) applyEventGlobal(w *models.World) {
	globalTrees := w.GlobalLimitedResources[models.TreeType]
	if (globalTrees > trees){
	w.GlobalLimitedResources[models.TreeType] -= trees
	}
}

func (b *badHarvest) getEventString() string {
	return fmt.Sprintf("As a dwindling eco-consciousness takes hold, the lands cease to be fertile. The world looses %d trees", trees)
}