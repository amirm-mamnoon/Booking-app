package repositories

import (
	"errors"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"gorm.io/gorm"
)

var (
	ErrRoomNotFound = errors.New("Room not found")
)

type RoomRepository interface {
	Create(room *models.Room) error
	GetByID(id uint) (*models.Room, error)
	GetAll() ([]models.Room, error)
	Update(room *models.Room) error
	Delete(room *models.Room) error
	List(offset int, limit int) ([]models.Room, int64, error)
}

type roomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) RoomRepository {
	return &roomRepository{db: db}
}

// Create implements [RoomRepository].
func (r *roomRepository) Create(room *models.Room) error {
	return r.db.Create(room).Error
}

// Delete implements [RoomRepository].
func (r *roomRepository) Delete(room *models.Room) error {
	return r.db.Delete(room).Error
}

// GetAll implements [RoomRepository].
func (r *roomRepository) GetAll() ([]models.Room, error) {
	var rooms []models.Room
	err := r.db.Find(&rooms).Error
	return rooms, err
}

// GetByID implements [RoomRepository].
func (r *roomRepository) GetByID(id uint) (*models.Room, error) {
	var room models.Room
	err := r.db.Preload("Availabilities").First(&room, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	return &room, nil
}

// Update implements [RoomRepository].
func (r *roomRepository) Update(room *models.Room) error {
	return r.db.Save(room).Error
}

func (r *roomRepository) List(offset int, limit int) ([]models.Room, int64, error) {
	var rooms []models.Room
	var total int64

	if err := r.db.Model(&models.Room{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Preload("Availabilities").
		Offset(offset).
		Limit(limit).
		Order("id ASC").
		Find(&rooms).Error

	return rooms, total, err
}
