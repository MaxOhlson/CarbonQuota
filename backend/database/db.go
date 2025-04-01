package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type GormDatabase struct {
	*gorm.DB
}


// for testing we want to use an inMemory DB instead
func InitDatabase(inMemory bool) *GormDatabase {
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

	// Return a new instance of GormDatabase
	return &GormDatabase{DB: db}
}

func (g *GormDatabase) AutoMigrate(dst ...interface{}) error {
	return g.DB.AutoMigrate(dst...)
}

func (g *GormDatabase) Save(value interface{}) error {
	return g.DB.Save(value).Error
}

func (g *GormDatabase) Create(value interface{}) error {
	return g.DB.Create(value).Error 
}

func (g *GormDatabase) Where(query interface{}, args ...interface{}) *gorm.DB {
	return g.DB.Where(query, args...)
}

func (g *GormDatabase) First(out interface{}, where ...interface{}) *gorm.DB {
	return g.DB.First(out, where...)
}
