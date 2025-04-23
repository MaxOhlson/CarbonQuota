package models_test

import (
	"CarbonQuest/gamelogic/models"
	"testing"
)

//Tests the standard creator function
func TestNewCityStandard(t *testing.T){
	expectedUsrname := "Test name"
	expectedResources := map[models.ResourceType]int{
		models.MoneyType: 		20000,
		models.CitizensType: 	100,
		models.ElectricityType:	200,
	}
	expectedElectricity := 200
	expectedBuildings := []models.Building{}
	
	c := models.NewCityStandard("Test name")
	if (c.Username != expectedUsrname){
		t.Errorf("Expected 'Test name' got %s", c.Username)
	}
	
	//TODO: Fixa så att det inte är hård kodat, antingen genom variabler eller 
	// genom att bara testa edge cases och saker osm inte får hända
	if (c.Resources[models.CitizensType] != 100){
		t.Errorf("Expected Resources length %d, got %d", len(expectedResources), len(c.Resources))
	}

	if (c.Resources[models.ElectricityType] != 200){
		t.Errorf("Expected Resources length %d, got %d", len(expectedResources), len(c.Resources))
	}

	if (c.Resources[models.MoneyType] != 20000){
		t.Errorf("Expected Resources length %d, got %d", len(expectedResources), len(c.Resources))
	}

	for key, value := range expectedResources{
		if c.Resources[key] != value{
			t.Errorf("Expected resource %v to be %d, got %d", key, value, c.Resources[key])
		}
	}
	if(c.ElectricityTickGeneration != expectedElectricity){
		t.Errorf("Expected electrcity tick generation to be %d, got %d", expectedElectricity, c.ElectricityTickGeneration)
	}
	if(len(c.Buildings) != len(expectedBuildings)){
		t.Errorf("Expected buildings length %d, got %d", len(expectedBuildings), len(c.Buildings))
	}
}

func TestNewCity(t *testing.T){
	expectedUsrname := "Test name"
	expectedResources := map[models.ResourceType]int{
		models.MoneyType: 		20000,
		models.CitizensType: 	100,
	}
	expectedElectricity := 200
	expectedBuildings := []models.Building{}

	c:= models.NewCity("Test name", 20000, 100, 200)
	t.Log(c.Resources)
	if (c.Username != expectedUsrname){
		t.Errorf("Expected 'Test name' got %s", c.Username)
	}
	
	if (c.Resources[models.MoneyType] != 20000){
		t.Errorf("Expected Money type to be %d, got %d", 20000, c.Resources[models.MoneyType])
	}
	if (c.Resources[models.CitizensType] != 100){
		t.Errorf("Expected Citizens to be %d, got %d", 100, c.Resources[models.CitizensType])
	}

	for key, value := range expectedResources{
		if c.Resources[key] != value{
			t.Errorf("Expected resource %v to be %d, got %d", key, value, c.Resources[key])
		}
	}
	if(c.ElectricityTickGeneration != expectedElectricity){
		t.Errorf("Expected electrcity tick generation to be %d, got %d", expectedElectricity, c.ElectricityTickGeneration)
	}
	if(len(c.Buildings) != len(expectedBuildings)){
		t.Errorf("Expected buildings length %d, got %d", len(expectedBuildings), len(c.Buildings))
	}
}

func TestCanApplyChanges(t *testing.T){
	c := models.NewCityStandard("Test name")
	bigNegativeChange := models.Resource{
		Type: 		models.TreeType,
		Amount: 	-10000,
	}

	smallNegativeChange := models.Resource{
		Type: 		models.MoneyType,
		Amount: 	-10,
	}

	smallPositiveChange := models.Resource{
		Type: 		models.TreeType,
		Amount: 	10,
	}

	bigPositiveChange := models.Resource{
		Type: 		models.TreeType,
		Amount: 	10000,
	}

	if (c.CanApplyChanges([]models.Resource{bigNegativeChange})){
		t.Errorf("Expected a newly created city to not be able to apply -10000 Tree")
	}

	if (!c.CanApplyChanges([]models.Resource{smallNegativeChange})){
		t.Errorf("Expected a newly created city to be able to apply -10 Tree")
	}

	if (!c.CanApplyChanges([]models.Resource{smallPositiveChange})){
		t.Errorf("Expected a newly created city to be able to apply +10 Tree")
	}

	if (!c.CanApplyChanges([]models.Resource{bigPositiveChange})){
		t.Errorf("Expected a newly created city to be able to apply +110 Tree")
	}
}

func TestConstructBuilding(t *testing.T){
	c:= models.NewCityStandard("Test Name")

	c.ConstructBuilding("sawmill")

	if len(c.Buildings) != 1 {
		t.Errorf("Expected city to have 1 sawmill, got %d", len(c.Buildings))
	}
	firstBuilding := c.Buildings[0]
	if (firstBuilding.GetName() != "sawmill" ){
		t.Errorf("Expected a sawmill, got %s", firstBuilding.GetName())
	}

	if (c.Resources[models.MoneyType] != 10000){
		t.Errorf("Expected a new city to have 10000 after a sawmill was bought, got %d", c.Resources[models.MoneyType])
	}

	c2 := models.NewCity("tester", 1, 1, 1)

	if c2.ConstructBuilding("sawmill"){
		t.Errorf("Expected a poor city to not be able to afford a sawmill")
	}
}
func TestTickCity(t *testing.T){
	c:= models.NewCityStandard("Test Name")
	if (!c.ConstructBuilding("sawmill")){
		t.Errorf("Could not construct sawmill, when it should have been able to")
	}
	c.Buildings[0].SetCitizens(15, c)
	// A sawmill costs 10000 money
	// and should produce 20 *10 tree, 20 * -10 Electricity

	c.TickCity()
	var (
		electricityGen	 int = 250 // 400 - 150
		money			 int = 10000 // 20000 - 10000
		tree 			 int = 150 // 15*10 from sawmill
	)
	if (c.Resources[models.TreeType] != tree) {
		t.Errorf("Expected city to have %d tree after tick, got %d", tree, c.Resources[models.TreeType])
	}
	if (c.Resources[models.MoneyType] != money) {
		t.Errorf("Expected city to have %d money after tick, got %d", money, c.Resources[models.MoneyType])
	}
	if (c.Resources[models.ElectricityType] != electricityGen) {
		t.Errorf("Expected city to have %d electricity after tick, got %d", electricityGen, c.Resources[models.ElectricityType])
	}
}
