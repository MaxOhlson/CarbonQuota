package models

type Building interface {
	Tick() []Resource   // returns a change, ex; [(Tree, 10), (Electricity, -10)] //tick costed 10 electricity but produced 10 tree    
	SetCitizens(int, *City) bool //if you have 20 citizens, set(10) returns 10, set(30) returns -10
	GetInfo() string // some nice print out of the building         
	GetCreationCost() []Resource // One time cost, array of resource (Type, Amount)  
	GetCitizens() int //returns amount of assigned citizens
}
 
type BuildingType int

const (
	SawmillType BuildingType = iota
	MineType
	CoalplantType
	SolarFarmType
	WindTurbineType
	NuclearPlantType
	HydroPlantType
)

func (r BuildingType) String() string {
	return [...]string{"Sawmill", "Mine", "Coalplant", "Solar Farm", 
					   "Wind Turbine", "Nuclear Plant", "Hydro Plant"}[r]
}
