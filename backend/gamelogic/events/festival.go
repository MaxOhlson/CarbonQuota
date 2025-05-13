package events

import (
	"CarbonQuest/gamelogic/models"
)

//TODO: Maybe a festival should cost money?

// festival är ett konkret Event som ger extra citizens lokalt
type festival struct{}

// NewFestival returnerar en instans av mineralVein som Event
func NewFestival() Event {
	return &festival{}
}

func (f *festival) isGlobalEvent() bool {
	return false
}

func (f *festival) getOddsLocal(c *models.City) int {
	h := c.Honor.HonorLevel
	if(h == 1 || h == 2){
		return 0
	}
	//annars är h = 4 eller 5
	odds := 6 - h
	return odds // så det blir 100% eller 50% chans om man har bra honor


}

func (f *festival) getOddsGlobal(w *models.World) int {
	return 0
}

func (f *festival) applyEventLocal(c *models.City) {
	h := c.Honor.HonorLevel //4 or 5
	//TODO: Add flat ammount if no citizens
	c.Resources[models.CitizensType] += c.Resources[models.CitizensType] * h / 10 
}

func (f *festival) applyEventGlobal(w *models.World) {
	// Ingen global effekt
}

func (f *festival) getEventString() string {
	return "Your citizens are so happy with their abundant existence that they throw a festival and have kids!"
}