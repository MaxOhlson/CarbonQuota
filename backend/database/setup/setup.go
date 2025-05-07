package DBsetup

import (
	"fmt"
	"log"

	"CarbonQuest/database"
	"CarbonQuest/gamelogic/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	DBInstance         *database.GormDatabase
	InMemoryDBInstance *database.GormDatabase
)

// Open the persistent database (users.db), inits if it doesn't already exist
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

// Initializes a separate in-memory database (for testing purposes)
// Initializes global variables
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

// Returns a persistent database (requires InitDatabase to have been called previously)
func GetDBInstance() *database.GormDatabase {
	if DBInstance == nil {
		log.Fatal("Persistent database not initialized")
	}
	return DBInstance
}

// Returns an in-memory database (requires InitInMemoryDatabase to have been called previously)
func GetInMemoryDBInstance() *database.GormDatabase {
	if InMemoryDBInstance == nil {
		log.Fatal("In-memory database not initialized")
	}
	return InMemoryDBInstance
}

// Modifies and migrates the database schema to match the models if they have changed
func SetupMigrations(db *database.GormDatabase) error {
	err := db.AutoMigrate(&models.JsonCity{})
	if err != nil {
		return fmt.Errorf("failed to migrate City: %v", err)
	}

	err = db.AutoMigrate(&models.User{})
	if err != nil {
		return fmt.Errorf("failed to migrate User: %v", err)
	}

	err = db.AutoMigrate(&models.JsonWorld{})
	if err != nil {
		return fmt.Errorf("failed to migrate World: %v", err)
	}

	return nil
}
