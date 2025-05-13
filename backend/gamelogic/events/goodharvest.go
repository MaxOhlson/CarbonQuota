package events

import (
	"CarbonQuest/gamelogic/models"
	"fmt"
)
//The ammount to give everyone NOTE it is used in badHarvest aswell
var (
	trees int = 10000
)

// mineralVein är ett konkret Event som ger extra pengar lokalt
type goodHarvest struct{}

// NewMineralVein returnerar en instans av mineralVein som Event
func NewGoodHarvest() Event {
	return &goodHarvest{}
}

func (g *goodHarvest) isGlobalEvent() bool {
	return true
}

func (g *goodHarvest) getOddsLocal(c *models.City) int {
	return 0
}

func (g *goodHarvest) getOddsGlobal(w *models.World) int {
	globalWater := w.GlobalLimitedResources[models.WaterType]
	//Loopa igenom varje stad, addera 10 000 för varje stad, om det är < globalWater så händer det med 10%, annars inte
	nrCities := len(w.Cities)
    waterNeeded := nrCities * 10000
	if waterNeeded >= globalWater{
		return 10
	}
	return 0

}

func (g *goodHarvest) applyEventLocal(c *models.City) {
	// Ingen lokal effekt
}

func (g *goodHarvest) applyEventGlobal(w *models.World) {
	w.GlobalLimitedResources[models.TreeType] += trees
}

func (g *goodHarvest) getEventString() string {
	return fmt.Sprintf("A bountiful harvest has arrived! The world gains %d trees", trees)
}