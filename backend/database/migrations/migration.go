// migrations.go
package main

import (
	"fmt"
	"log"

	DBsetup "CarbonQuest/database/setup"
)

// Run this code piece before first use
func main() {
	// db := DBsetup.InitDatabase(false)
	// Get the shared database instance
	db := DBsetup.GetDBInstance()

	// Run migrations
	err := DBsetup.SetupMigrations(db)
	if err != nil {
		log.Fatal("Migrations failed: ", err)
	}

	fmt.Println("Migrations completed successfully.")
}
