package events

import (
	"math/rand/v2"

	"CarbonQuest/gamelogic/models"
)

// / Event interface
type Event interface {
	/// isGlobalEvent() -> bool
	/// Use this to decide which function path to follow, local or global
	isGlobalEvent() bool
	/// getOddsLocal(City) -> int
	getOddsLocal(c *models.City) int
	/// getOddsGlobal(World) -> int
	getOddsGlobal(w *models.World) int
	/// applyEventLocal(City)
	applyEventLocal(c *models.City)
	/// applyEventGlobal(World)
	applyEventGlobal(w *models.World)
	/// getEventString() -> string
	getEventString() string
}

// / caller for external modules ////
// TODO: Behöver man göra såhär? nyfiken
func IsGlobalEvent(e Event) bool {
	return e.isGlobalEvent()
}

func GetOddsLocal(e Event, c *models.City) int {
	return e.getOddsLocal(c)
}

func GetOddsGlobal(e Event, w *models.World) int {
	return e.getOddsGlobal(w)
}

func ApplyEventLocal(e Event, c *models.City) {
	e.applyEventLocal(c)
}

func ApplyEventGlobal(e Event, w *models.World) {
	e.applyEventGlobal(w)
}

func GetEventString(e Event) string {
	return e.getEventString()
}

// / RollDice(Int: Chance) -> bool,
// / EX: RollDice(50) , chance is 1-50, return true if roll = 1, false otherwise
func RollDice(chance int) bool {
	if chance == 0 {
		return false
	}
	return rand.IntN(chance) == 1
}

/// Example on how to implement an event

/*
type ExampleEvent struct {
  // / isGlobalEvent() -> bool
  // / Use this to decide which function path to follow, local or global
  isGlobalEvent() bool {
    return false
  }
  // / getOddsLocal(City) -> int
  // / getOddsLocal returns the chance of the event happening in the city
  getOddsLocal(c *models.City) int {
    return 50
  }
  // / getOddsGlobal(World) -> int
  // / getOddsGlobal returns the chance of the event happening in the world
  getOddsGlobal(w *models.World) int {
    return 50
  }
  // / applyEventLocal(City) -> City
  // / applyEventLocal applies the event to the city
  applyEventLocal(c *models.City) *models.City {
    return c
  }
  // / applyEventGlobal(World) -> World
  // / applyEventGlobal applies the event to the world
  applyEventGlobal(w *models.World) *models.World {
    return w
  }
  // / getEventString() -> string
  // / getEventString returns the name of the event
  getEventString() string {
    return "Example Event"
  }
}
*/
