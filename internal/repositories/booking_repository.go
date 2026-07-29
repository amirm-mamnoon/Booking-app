package repositories

import (
	"errors"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"gorm.io/gorm"
)

var (
	ErrBookingNotFound = errors.New("Booking Not Found")
)

type BookingRepository interface {
	Create(booking *models.Booking) error
	GetByID(id uint) (*models.Booking, error)
	GetByUserID(userID uint) ([]models.Booking, error)
	GetOverlappingBookings(roomID uint, start time.Time, end time.Time) ([]models.Booking, error)
	Update(booking *models.Booking) error
	List(roomID *uint, from *time.Time, to *time.Time) ([]models.Booking, error)
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) List(roomID *uint, from *time.Time, to *time.Time) ([]models.Booking, error) {
	var bookings []models.Booking
	query := r.db.Model(&models.Booking{}).Preload("User").Preload("Room")

	if roomID != nil {
		query = query.Where("room_id = ?", *roomID)
	}

	if from != nil {
		query = query.Where("end_time >= ?", *from)
	}

	if to != nil {
		query = query.Where("start_time <= ?", *to)
	}

	err := query.Order("start_time ASC").Find(&bookings).Error

	return bookings, err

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
	// Standard interval-overlap test: two ranges [start,end) overlap if
	// existing.start < newEnd AND existing.end > newStart. Using start/end
	// on both sides (instead of comparing against different bounds) is what
	// makes this also catch exact-duplicate and partial-overlap bookings,
	// while still allowing back-to-back bookings (existing.end == newStart).
	err := r.db.Where("room_id = ? AND status != ?", roomID, "cancelled").
		Where("start_time < ? AND end_time > ?", end, start).
		Find(&bookings).Error

	return bookings, err
}

func (r *bookingRepository) Update(booking *models.Booking) error {
	return r.db.Save(booking).Error
}

func (r *bookingRepository) GetByUserID(userID uint) ([]models.Booking, error) {
	var bookings []models.Booking
	err := r.db.Where("user_id = ?", userID).Find(&bookings).Error
	return bookings, err
}
