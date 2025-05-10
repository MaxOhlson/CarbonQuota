package events

import (
	"CarbonQuest/gamelogic/models"
	"math/rand"
)

type pandemic struct {
}

//Encapsulated variables for balancing
var (
	highPollution int = 9000
	mediumPollution int = 2000
)

// NewMineralVein returnerar en instans av mineralVein som Event
func NewPandemic() Event {
	return &pandemic{}
}

func (e *pandemic) isGlobalEvent() bool {
	return false
}

func (e *pandemic) getOddsLocal(c *models.City) int {
	return 0
}

func (e *pandemic) getOddsGlobal(w *models.World) int {
	w1 := w.Environment.Amount 

	if (w1 >= highPollution){
		return 1
	}
	if (w1 >= mediumPollution){
		b := w1 % 1000
		return 10-b

	}
	return 0 
}

func (e *pandemic) applyEventLocal(c *models.City) {
}

// TODO: är det bättre balanserat? om man har mer än 20 blir man av med 5%, annars om man har mer än noll får man -1
func (e *pandemic) applyEventGlobal(w *models.World) {
	for _, c := range w.Cities {
		if c.Resources[models.CitizensType] == 0 {
			continue
		} else if c.Resources[models.CitizensType] >= 20 {
			lossPercentage := rand.Intn(5) + 3 // Random loss between 3% and 7%
			loss := c.Resources[models.CitizensType] * lossPercentage / 100
			if loss < 1 {
				loss = 1 // Ensure at least 1 citizen is lost
			}
			c.Resources[models.CitizensType] -= loss
		} else {
			c.Resources[models.CitizensType] -= 1
		}
	}
}

func (e *pandemic) getEventString() string {
	return "As revenge for hurting her, mother nature has unleashed a tropical pandemic"
}
