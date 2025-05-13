package events

import (
	"CarbonQuest/gamelogic/models"
)

// mineralVein är ett konkret Event som ger extra pengar lokalt
type mineralVein struct{}

// NewMineralVein returnerar en instans av mineralVein som Event
func NewMineralVein() Event {
	return &mineralVein{}
}

func (e *mineralVein) isGlobalEvent() bool {
	return false
}

func (e *mineralVein) getOddsLocal(c *models.City) int {
	// Här kan du basera odds på stadens status
	var hasMine = false
	var hasWorkers = false
	for _, b := range c.Buildings {
		if b.GetName() == "mine"{
			hasMine = true
			if b.GetCitizens() >= 1 {
				hasWorkers = true
			}
		}
	}
	if hasMine && hasWorkers{
		return 6
	}
	return 0
}

func (e *mineralVein) getOddsGlobal(w *models.World) int {
	return 0
}

func (e *mineralVein) applyEventLocal(c *models.City) {
	// Ge staden 10000 pengar
	c.Resources[models.MoneyType] += 10000
}

func (e *mineralVein) applyEventGlobal(w *models.World) {
	// Ingen global effekt
}

func (e *mineralVein) getEventString() string {
	return "You struck a gold vein in the coal mines! +10000 money"
}