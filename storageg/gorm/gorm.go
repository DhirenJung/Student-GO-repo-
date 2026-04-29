package gormdb

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Student struct {
	Id    uint `gorm:"primaryKey"`
	Name  string
	Email string
	Age   int
}

func InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("students.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	// auto migrate the student
	db.AutoMigrate(&Student{})
	return db, nil
}
