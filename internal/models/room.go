package models

import (
	"time"

	"gorm.io/gorm"
)

type Room struct {
	ID             uint               `gorm:"primaryKey;autoIncrement"`
	Name           string             `gorm:"type:varchar(100);not null;uniqueIndex"`
	Capacity       int                `gorm:"not null"`
	Location       string             `gorm:"type:varchar(255);not null"`
	Description    string             `gorm:"type:text"`
	Availabilities []RoomAvailability // Tags moved to child
	Bookings       []Booking          // Tags moved to child
	CreatedAt      time.Time          `gorm:"autoCreateTime"`
	UpdatedAt      time.Time          `gorm:"autoUpdateTime"`
	DeletedAt      gorm.DeletedAt     `gorm:"index"`
}
