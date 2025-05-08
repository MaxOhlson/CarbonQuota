package events

import (
	"CarbonQuest/gamelogic/models"
)

type pandemic struct {
}

// NewMineralVein returnerar en instans av mineralVein som Event
func NewPandemic() Event {
	return &pandemic{}
}

func (e *pandemic) isGlobalEvent() bool {
	return false
}

func (e *pandemic) getOddsLocal(c *models.City) int {
	return 0;
}

func (e *pandemic) getOddsGlobal(w *models.World) int{
	return 20;
}

func (e *pandemic) applyEventLocal(c *models.City){
	return
}

func (e *pandemic) applyEventGlobal(w *models.World) {
	for _,c := range w.Cities{
		if (c.Resources[models.CitizensType] >= 10){
			c.Resources[models.CitizensType] -= 10
		} else {
			c.Resources[models.CitizensType] = 0
		}
	}
}

func (e *pandemic) getEventString() string {
	return "As revenge for hurting her, mother nature has unleashed a tropical pandemic"
}
