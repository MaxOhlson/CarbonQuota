// migrations.go
package main

import (
	DBsetup "CarbonQuest/database/setup"
	"fmt"
	"log"
)

//Run this code piece before first use
func main() {
	// Get the shared database instance
	db := DBsetup.GetDBInstance()

	// Run migrations
	err := DBsetup.SetupMigrations(db)
	if err != nil {
		log.Fatal("Migrations failed: ", err)
	}

	fmt.Println("Migrations completed successfully.")
}


