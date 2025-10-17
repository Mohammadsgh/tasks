package database

import (
	"context"
	"database/sql"
	"fmt"
	"go.uber.org/fx"
	"log"
	"tasks/config"
	"tasks/internal/core/domain"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresDB(lc fx.Lifecycle, cfg config.Database) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.HOST,
		cfg.User,
		cfg.PASSWORD,
		cfg.NAME,
		cfg.PORT,
	)
	var db *gorm.DB
	var err error
	var dbConn *sql.DB
	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			dbConn, err = db.DB()
			if err == nil && dbConn != nil && dbConn.Ping() == nil {
				log.Println("Connected to Postgres successfully")
				break
			}
		}

		log.Printf("Waiting for database... (%d/10)\n", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Could not connect to database after 10 attempts: %v", err)
	}

	if err := db.AutoMigrate(&domain.Task{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			err = dbConn.Close()
			if err != nil {
				return err
			}
			return nil
		},
	})

	return db
}
