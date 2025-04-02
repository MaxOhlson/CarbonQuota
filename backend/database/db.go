package database

// Implements funktions required by DB interface in models/building

import (
	"gorm.io/gorm"
)

type GormDatabase struct {
	*gorm.DB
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

func (g *GormDatabase) Model(value interface{}) *gorm.DB {
    return g.DB.Model(value)
}