package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"log"

	"go-webapp/internal/models"
)

var DB *gorm.DB

// InitDB initializes the database connection and performs auto-migrations
func InitDB(dataSourceName string) {
	DB, err := gorm.Open(sqlite.Open(dataSourceName), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error connecting to database with GORM: %v", err)
	}
	log.Println("Database connection successful")

	// --- Auto Migration---
	log.Println("Running GORM auto-migrations...")
	err = DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("Error running GORM auto-migration: %v", err)
	}
	log.Println("GORM auto-migrations complete")

	// sqlDB, err := DB.DB()
	// if err != nil {
	// 	log.Fatalf("Error getting underlying sql.DB: %v", err)
	// }
}

// CloseDB closes the database connection on app shutdown
func CloseDB() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			log.Printf("Error getting underlying sqlDB to close: %v", err)
			return
		}
		err = sqlDB.Close()
		if err != nil {
			log.Printf("Error closing database: %v", err)
		}
		log.Println("Connection to database closed by GORM")
	}
}
