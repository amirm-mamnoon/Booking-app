package repositories

import (
	"github.com/amirm-mamnoon/booking-app/internal/models"
	"gorm.io/gorm"
)

type RoomAvailabilityRepository interface {
	Create(availability *models.RoomAvailability) error
	GetByRoomID(roomID uint) ([]models.RoomAvailability, error)
	Delete(id uint) error
	DeleteByRoomID(roomID uint) error
}

type roomAvailabilityRepository struct {
	db *gorm.DB
}

func NewRoomAvailabilityRepository(db *gorm.DB) RoomAvailabilityRepository {
	return &roomAvailabilityRepository{db: db}
}

// Create implements [RoomAvailabilityRepository].
func (r *roomAvailabilityRepository) Create(availability *models.RoomAvailability) error {
	return r.db.Create(availability).Error
}

// Delete implements [RoomAvailabilityRepository].
func (r *roomAvailabilityRepository) Delete(id uint) error {
	return r.db.Delete(&models.RoomAvailability{}, id).Error
}

// DeleteByRoomID implements [RoomAvailabilityRepository].
func (r *roomAvailabilityRepository) DeleteByRoomID(roomID uint) error {
	return r.db.Where("room_id = ?", roomID).Delete(&models.RoomAvailability{}).Error
}

// GetByRoomID implements [RoomAvailabilityRepository].
func (r *roomAvailabilityRepository) GetByRoomID(roomID uint) ([]models.RoomAvailability, error) {
	var availabilities []models.RoomAvailability
	err := r.db.Where("room_id = ?", roomID).Find(&availabilities).Error
	return availabilities, err
}
