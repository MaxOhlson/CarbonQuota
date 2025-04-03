package DBsetup

import (
	"fmt"
	"log"

	"CarbonQuest/database"
	"CarbonQuest/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DBInstance *database.GormDatabase
var InMemoryDBInstance *database.GormDatabase

// Initierar persistent databas (users.db) om den inte redan finns
func InitDatabase() *database.GormDatabase {
	if DBInstance != nil {
		return DBInstance
	}

	db, err := gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to persistent database:", err)
	}

	DBInstance = &database.GormDatabase{DB: db}

	err = SetupMigrations(DBInstance)
	if err != nil {
		log.Fatal("migrations failed (persistent):", err)
	}

	return DBInstance
}

// Initierar en separat in-memory databas
func InitInMemoryDatabase() *database.GormDatabase {
	if InMemoryDBInstance != nil {
		return InMemoryDBInstance
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to in-memory database:", err)
	}

	InMemoryDBInstance = &database.GormDatabase{DB: db}

	err = SetupMigrations(InMemoryDBInstance)
	if err != nil {
		log.Fatal("migrations failed (in-memory):", err)
	}

	return InMemoryDBInstance
}

// Returnerar persistent databas (kräver att InitDatabase körts först)
func GetDBInstance() *database.GormDatabase {
	if DBInstance == nil {
		log.Fatal("Persistent database not initialized")
	}
	return DBInstance
}

// Returnerar in-memory databas (kräver att InitInMemoryDatabase körts först)
func GetInMemoryDBInstance() *database.GormDatabase {
	if InMemoryDBInstance == nil {
		log.Fatal("In-memory database not initialized")
	}
	return InMemoryDBInstance
}

// Gemensam migrationsfunktion om man vill göra det manuellt och sköta ändringar manuellt
// men verkar inte finnas någon anledning, gorm är idempotent???
func SetupMigrations(db *database.GormDatabase) error {
	err := db.AutoMigrate(&models.City{})
	if err != nil {
		return fmt.Errorf("failed to migrate City: %v", err)
	}

	err = db.AutoMigrate(&models.User{})
	if err != nil {
		return fmt.Errorf("failed to migrate User: %v", err)
	}

	return nil
}
