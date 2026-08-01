package models

import (
	"time"

	"gorm.io/gorm"
)

type Booking struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RoomID    uint           `gorm:"not null;index:idx_room_dates" json:"room_id"`
	Room      Room           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"room,omitempty"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	User      User           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user,omitempty"`
	StartTime time.Time      `gorm:"not null;index:idx_room_dates" json:"start_time"`
	EndTime   time.Time      `gorm:"not null;index:idx_room_dates" json:"end_time"`
	Status    string         `gorm:"type:varchar(20);not null;default:'confirmed'" json:"status"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
