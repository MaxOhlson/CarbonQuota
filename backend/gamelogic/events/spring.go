package events

import (
	"CarbonQuest/gamelogic/models"
	"fmt"
)

var(
	increase int = 1000
	strikeSpringChance int = 6
)

// strikeSpring är ett konkret Event som ger extra pengar lokalt
type strikeSpring struct{}

// NewMineralVein returnerar en instans av strikeSpring som Event
func NewStrikeSpring() Event {
	return &strikeSpring{}
}

func (s *strikeSpring) isGlobalEvent() bool {
	return false
}

func (s *strikeSpring) getOddsLocal(c *models.City) int {
	//if you have a forestdome, you have a chance of striking a spring 
	for _,b := range c.Buildings{
		if b.GetName() == "forestdome"{
			return strikeSpringChance
		}
	}
	return 0
}

func (s *strikeSpring) getOddsGlobal(w *models.World) int {
	return 0
}

func (s *strikeSpring) applyEventLocal(c *models.City) {
	c.Resources[models.WaterType] += increase
}

func (s *strikeSpring) applyEventGlobal(w *models.World) {
	// Ingen global effekt
}

func (s *strikeSpring) getEventString() string {
	return fmt.Sprintf("Your planting of trees has resulted in the formation of a natural spring nearby, +%d water", increase)
}