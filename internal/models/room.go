package models

import (
	"time"

	"gorm.io/gorm"
)

type Room struct {
	ID             uint               `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string             `gorm:"type:varchar(100);not null;uniqueIndex" json:"name"`
	Capacity       int                `gorm:"not null" json:"capacity"`
	Location       string             `gorm:"type:varchar(255);not null" json:"location"`
	Description    string             `gorm:"type:text" json:"description"`
	Availabilities []RoomAvailability `json:"availabilities,omitempty"`
	Bookings       []Booking          `json:"bookings,omitempty"`
	CreatedAt      time.Time          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time          `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt     `gorm:"index" json:"deleted_at,omitempty"`
}
