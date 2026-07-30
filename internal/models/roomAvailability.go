package models

import (
	"time"

	"gorm.io/gorm"
)

type RoomAvailability struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RoomID    uint           `gorm:"not null;index" json:"room_id"`
	Room      Room           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"room,omitempty"`
	DayOfWeek int            `gorm:"not null;check:day_of_week >= 0 AND day_of_week <= 6" json:"day_of_week"`
	StartTime string         `gorm:"type:varchar(10);not null" json:"start_time"`
	EndTime   string         `gorm:"type:varchar(10);not null" json:"end_time"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
