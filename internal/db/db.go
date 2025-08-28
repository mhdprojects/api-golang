package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"mhdprojects.com/go-backend-projects/internal/config"
	"mhdprojects.com/go-backend-projects/internal/model"
)

func New(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.AuditLog{},
		&model.BlacklistedToken{},
		&model.Category{},
		&model.Product{},
	); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	return db
}
