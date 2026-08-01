package services

import (
	"errors"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
	"github.com/jackc/pgx/v5/pgconn"
)

type BookingFilter struct {
	RoomID *uint
	From   *time.Time
	To     *time.Time
}

type BookingService interface {
	Create(userID uint, roomID uint, start time.Time, end time.Time) (*models.Booking, error)
	CancelBooking(bookingID uint, userID uint) error
	GetBookingByID(bookingID uint) (*models.Booking, error)
	GetUserBookings(userID uint) ([]models.Booking, error)
	GetRoomBookings(filter BookingFilter) ([]models.Booking, error)
}

type bookingService struct {
	bookingRepo repositories.BookingRepository
	roomRepo    repositories.RoomRepository
}

func NewBookingService(bookingRepo repositories.BookingRepository,
	roomRepo repositories.RoomRepository) BookingService {

	return &bookingService{
		bookingRepo: bookingRepo,
		roomRepo:    roomRepo,
	}
}

// GetRoomBookings implements [BookingService].
func (s *bookingService) GetRoomBookings(filter BookingFilter) ([]models.Booking, error) {
	return s.bookingRepo.List(filter.RoomID, filter.From, filter.To)
}

// CancelBooking implements [BookingService].
func (s *bookingService) CancelBooking(bookingID uint, userID uint) error {
	booking, err := s.bookingRepo.GetByID(bookingID)
	if err != nil {
		if err.Error() == "Booking Not Found" {
			return ErrBookingNotFound
		}
		return err
	}
	if booking == nil {
		return ErrBookingNotFound
	}

	if userID != booking.UserID {
		return ErrUnauthorizedCancel
	}

	if time.Now().After(booking.StartTime) {
		return ErrBookingCancelTooLate
	}

	booking.Status = "cancelled"

	return s.bookingRepo.Update(booking)
}

func (s *bookingService) GetBookingByID(bookingID uint) (*models.Booking, error) {
	return s.bookingRepo.GetByID(bookingID)
}

func (s *bookingService) GetUserBookings(userID uint) ([]models.Booking, error) {
	return s.bookingRepo.GetByUserID(userID)
}

// Create implements [BookingService].
func (s *bookingService) Create(userID uint, roomID uint, start time.Time, end time.Time) (*models.Booking, error) {

	if !start.Before(end) {
		return nil, ErrInvalidTime
	}

	room, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	reqDay := int(start.Weekday())
	reqStartTimeStr := start.Format("15:04:05")
	reqEndTimeStr := end.Format("15:04:05")

	isAvailable := false
	for _, avail := range room.Availabilities {
		if (avail.DayOfWeek == reqDay) && (reqStartTimeStr >= avail.StartTime) && (reqEndTimeStr <= avail.EndTime) {
			isAvailable = true
			break
		}
	}

	if !isAvailable {
		return nil, ErrRoomNotAvailable
	}

	overlaps, err := s.bookingRepo.GetOverlappingBookings(roomID, start, end)
	if err != nil {
		return nil, err
	}
	if len(overlaps) > 0 {
		return nil, ErrRoomAlreadyBooked
	}

	newBooking := &models.Booking{
		RoomID:    roomID,
		UserID:    userID,
		StartTime: start,
		EndTime:   end,
		Status:    "confirmed",
	}

	err = s.bookingRepo.Create(newBooking)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			return nil, ErrOverlapDetectedByDB
		}
		return nil, err
	}

	return newBooking, nil
}
