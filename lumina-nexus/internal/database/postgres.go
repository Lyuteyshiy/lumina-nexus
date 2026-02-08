package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// RWAEvent represents the schema for indexed blockchain events
type RWAEvent struct {
	gorm.Model
	TxHash      string `gorm:"uniqueIndex"`
	AssetID     string
	Amount      string
	L1SyncHash  string
	IsProcessed bool
}

func InitDB() *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("[DB] Failed to connect: %v", err)
	}

	// Ensure the database table exists
	db.AutoMigrate(&RWAEvent{})
	return db
}
