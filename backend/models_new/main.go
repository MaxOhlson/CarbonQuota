package main

import (
	"fmt"
	"models/models"
)

func main() {
	r := models.Resource{Type: models.SteelType, Amount: 10}
	fmt.Println("Produced:", r.Type) // Output: Produced: Metal


}