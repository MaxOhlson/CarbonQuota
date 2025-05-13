package events

import (
	"CarbonQuest/gamelogic/models"
)

var (
	mediumCarbonFootprint int = 30000
)

// fungal infaction är ett Event som ger mindre trä lokalt
type fungalInfection struct{}

// NewFestival returnerar en instans av fungalInfection som Event
func NewFungalInfection() Event {
	return &fungalInfection{}
}

func (f *fungalInfection) isGlobalEvent() bool {
	return false
}

func (f *fungalInfection) getOddsLocal(c *models.City) int {
	if (c.Resources[models.TreeType] <= 5){ //a fungal infection needs a minimum ammount of wood to happen
		return 0
	}
	if (c.Resources[models.CarbonFootprintType] >= mediumCarbonFootprint){
	return c.Honor.HonorLevel // return an honor based chance if you have enough carbonfootprint
	}
	return 0
}

func (f *fungalInfection) getOddsGlobal(w *models.World) int {
	return 0
}

func (f *fungalInfection) applyEventLocal(c *models.City) {
	//a fungal infection makes you loose 20% of your wood reserves
	looser  := float64(c.Resources[models.TreeType]) * 0.2
	toLoose := int(looser)
	//since we check in odds that players tree > 5, we dont need to check minimum reqs here 
	c.Resources[models.TreeType] -= toLoose


}

func (f *fungalInfection) applyEventGlobal(w *models.World) {
	// Ingen global effekt
}

func (f *fungalInfection) getEventString() string {
	return "The pollution and temperature is high, and conditions are ripe for fungal infections. It gnaws away at your wood reserves!"
}