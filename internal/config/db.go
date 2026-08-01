package config

import (
	"fmt"
	"log"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBConfig struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	SSLMode    string
}

func LoadConfig() *DBConfig {
	_ = godotenv.Load()

	return &DBConfig{
		DBHost:     GetString("DB_HOST", "localhost"),
		DBPort:     GetInt("DB_PORT", 5432),
		DBUser:     GetString("DB_USER", "postgres"),
		DBPassword: GetString("DB_PASSWORD", "password"),
		DBName:     GetString("DB_NAME", "booking-db"),
		SSLMode:    GetString("SSL_MODE", "disable"),
	}
}

func (c *DBConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=UTC",
		c.DBHost, c.DBUser, c.DBPassword, c.DBName, c.DBPort, c.SSLMode,
	)
}

func InitDB(cfg *DBConfig) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.GetDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to DB, err: %v\n", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB from gorm.DB, err: %v\n", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(15 * time.Minute)

	log.Println("Database connection pool established")

	err = db.AutoMigrate(
		// TODO: add models as they are created.
		&models.User{},
		&models.Room{},
		&models.RoomAvailability{},
		&models.Booking{},
	)
	if err != nil {
		log.Fatalf("Failed to auto-migrate database schema: %v", err)
	}
	if result := db.Exec("CREATE EXTENSION IF NOT EXISTS btree_gist;"); result.Error != nil {
		log.Fatalf("Failed to create btree_gist extension: %v\n", result.Error)
	}

	const exclusionConstraint = `
	DO $$ 
	BEGIN 
		IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'no_overlapping_bookings') THEN 
			ALTER TABLE bookings 
			ADD CONSTRAINT no_overlapping_bookings 
			EXCLUDE USING gist (
				room_id WITH =, 
				tstzrange(start_time, end_time) WITH &&
			) 
			WHERE (status != 'cancelled'); 
		END IF; 
	END; 
	$$;`

	if result := db.Exec(exclusionConstraint); result.Error != nil {
		log.Fatalf("Failed to add exclusion constraint: %v\n", result.Error)
	}

	return db
}
