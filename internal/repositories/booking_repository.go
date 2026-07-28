package repositories

import (
	"errors"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"gorm.io/gorm"
)

var (
	ErrBookingNotFound = errors.New("Booking not found")
)

type BookingRepository interface {
	Create(booking *models.Booking) error
	GetByID(id uint) (*models.Booking, error)
	GetOverlappingBookings(roomID uint, start time.Time, end time.Time) ([]models.Booking, error)
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(booking *models.Booking) error {
	return r.db.Create(booking).Error
}

func (r *bookingRepository) GetByID(id uint) (*models.Booking, error) {
	var booking models.Booking
	err := r.db.First(&booking, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) GetOverlappingBookings(roomID uint, start, end time.Time) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Where("room_id = ? AND status != 'canceled'", roomID).
		Where("start_time < ? AND end_time > ?", start, end).
		Find(&bookings).Error

	return bookings, err
}
