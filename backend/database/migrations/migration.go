// migrations.go
package main

import (
	"fmt"
	"log"

	DBsetup "CarbonQuest/database/setup"
)

// Finns ingen mening med denna kod för tillfället, det är om vi i framtiden vill ha mer
// kontroll när vi uppdaterar en strukt i databasen eller om databasen blir tillräckligt stor.

// (Minimal) prestandakostnad
// AutoMigrate() måste göra en koll mot tabellens schema varje gång appen startar
// Den kör SQL bakom kulisserna: typ PRAGMA table_info(...) i SQLite
// Den försöker synka din modell med tabellen – även om den inte ändrar något
func main() {
	db := DBsetup.InitDatabase()

	// Run migrations
	err := DBsetup.SetupMigrations(db)
	if err != nil {
		log.Fatal("Migrations failed: ", err)
	}

	fmt.Println("Migrations completed successfully.")
}
