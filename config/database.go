package config

import (
	"fmt"
	"go-gin-clean-arch/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(cfg *Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	// Auto migrate schemas
	err = db.AutoMigrate(
		&model.User{},
		&model.Note{},
	)
	if err != nil {
		return nil, err
	}

	// Create default admin user if not exists
	createDefaultAdmin(db)

	return db, nil
}

func createDefaultAdmin(db *gorm.DB) {
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count > 0 {
		return
	}

	// Create default admin user
	// username: admin, password: admin123
	db.Create(&model.User{
		Username: "admin",
		Password: "$2a$10$X5dvYr9p2RJxZy7l8y9oIeCFEhhDmKbzHeJbSzNd/ezqoe/7aE.8i",
		Email:    "admin@example.com",
		Role:     "admin",
	})
}