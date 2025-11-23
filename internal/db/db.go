package db

import (
	"avito_project/internal/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.PullRequest{},
		&models.Team{},
		&models.TeamMember{},
	)
	if err != nil {
		log.Fatalf("failed to auto-migrate database: %v", err)
	}

	log.Println("Database migrated successfully")
	return db
}
