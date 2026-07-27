package models

import (
	"time"

	"gorm.io/gorm"
)

type RoomAvailability struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"`
	RoomID    uint           `gorm:"not null;index"`
	Room      Room           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"` // Constraint goes here!
	DayOfWeek int            `gorm:"not null;check:day_of_week >= 0 AND day_of_week <= 6"`
	StartTime string         `gorm:"type:time;not null"`
	EndTime   string         `gorm:"type:time;not null"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
