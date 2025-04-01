package models

type World struct {
	cities []City
	environment Resource
	
}

func NewWorld() *World {
	return &World{
		cities: []City{},
		environment: Resource{Type: EnvironmentType, Amount: 0},
	}
}

func AddCity(w *World, username string) *City{

	c := NewCity(username)
	w.cities = append(w.cities, *c)

	return c
}
func Tick(w *World) []Resource {
	var pollutionChange int;
	for _, c := range w.cities {
        pollutionChange += TickCity(&c)
    }
	w.environment.Amount += pollutionChange
	return []Resource{w.environment}
}