package database

import (
	"log"

	"blog-forge/internal/model"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&model.User{},
		&model.Article{},
	)

	if err != nil {
		log.Fatal("migration failed: ", err)
	}

	log.Println("Database migrated")
}
