package models

import (
	"time"

	"gorm.io/gorm"
)

// RoomAvailability defines the weekly schedule when a room can be booked.
type RoomAvailability struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"`
	RoomID    uint           `gorm:"not null;index"`
	Room      Room           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	DayOfWeek int            `gorm:"not null;check:day_of_week >= 0 AND day_of_week <= 6"`
	StartTime string         `gorm:"type:varchar(10);not null"`
	EndTime   string         `gorm:"type:varchar(10);not null"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
