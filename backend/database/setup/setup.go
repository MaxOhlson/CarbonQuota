package DBsetup

import (
	"CarbonQuest/database"
	"CarbonQuest/models"
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DBInstance *database.GormDatabase

// initiera en inMemory databas (Testing) eller en handle till aktiv persistent DB
func InitDatabase(inMemory bool) *database.GormDatabase {
	if DBInstance != nil {
		return DBInstance //if we already have Instance we dont create a new one 
	}

	var db *gorm.DB
	var err error

	if inMemory {
		// Use an in-memory SQLite database
		db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	} else {
		// Use a file-based SQLite database
		db, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	}

	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	DBInstance = &database.GormDatabase{DB: db}
	return DBInstance
}

// returns the persistent database if exist
func GetDBInstance() *database.GormDatabase {
	if DBInstance == nil {
		log.Fatal("Database is not initialized")
	}
	return DBInstance
}


// A in memory Database used for testing, returns a clean one 
func GetInMemoryDB() *database.GormDatabase {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect in-memory database: ", err)
	}

	return &database.GormDatabase{DB: db}
}


// Run all migrations, only once after setup
func SetupMigrations(db *database.GormDatabase) error {
	err := db.AutoMigrate(&models.City{})
	if err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	err = db.AutoMigrate(&models.User{})
	if err != nil {
	     return fmt.Errorf("failed to run migrations: %v", err)
	}

	return nil
}
