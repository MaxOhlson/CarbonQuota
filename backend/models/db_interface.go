package models

import (
	"gorm.io/gorm"
)

type Database interface {
	AutoMigrate(dst ...interface{}) error
	Save(value interface{}) error
	Create(value interface{}) error
	Where(query interface{}, args ...interface{}) *gorm.DB
	First(out interface{}, where ...interface{}) *gorm.DB
	Model(value interface{}) *gorm.DB
}