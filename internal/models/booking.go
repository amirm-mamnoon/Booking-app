package models

import (
	"time"

	"gorm.io/gorm"
)

type Booking struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"`
	RoomID    uint           `gorm:"not null;index:idx_room_dates"`
	Room      Room           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"` // Constraint goes here!
	UserID    uint           `gorm:"not null;index"`
	User      User           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"` // Constraint goes here!
	StartTime time.Time      `gorm:"not null;index:idx_room_dates"`
	EndTime   time.Time      `gorm:"not null;index:idx_room_dates"`
	Status    string         `gorm:"type:varchar(20);not null;default:'confirmed'"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
