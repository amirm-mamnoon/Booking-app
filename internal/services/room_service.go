package services

import (
	"errors"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
)

var (
	ErrInvalidCreateRoomInput = errors.New("Invalid input values")
)

type AvailabilityInput struct {
	DayOfWeek int    `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type CreateRoomInput struct {
	Name           string              `json:"name"`
	Capacity       int                 `json:"capacity"`
	Location       string              `json:"location"`
	Description    string              `json:"description"`
	Availabilities []AvailabilityInput `json:"availabilities"`
}

type TimeSlot struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

type RoomService interface {
	Create(input CreateRoomInput) (*models.Room, error)
	ListRooms(page int, limit int) ([]models.Room, int64, error)
	GetRoomByID(roomID uint) (*models.Room, error)
	GetAvailableSlot(roomID uint, from time.Time, to time.Time) ([]TimeSlot, error)
}
type roomService struct {
	roomRepo    repositories.RoomRepository
	bookingRepo repositories.BookingRepository
}

func NewRoomService(roomRepo repositories.RoomRepository,
	bookingRepo repositories.BookingRepository) RoomService {
	return &roomService{
		roomRepo:    roomRepo,
		bookingRepo: bookingRepo,
	}
}

// Create implements [RoomService].
func (s *roomService) Create(input CreateRoomInput) (*models.Room, error) {
	if input.Name == "" || input.Capacity <= 0 {
		return nil, ErrInvalidCreateRoomInput
	}

	room := &models.Room{
		Name:        input.Name,
		Capacity:    input.Capacity,
		Location:    input.Location,
		Description: input.Description,
	}

	for _, a := range input.Availabilities {
		room.Availabilities = append(room.Availabilities, models.RoomAvailability{
			DayOfWeek: a.DayOfWeek,
			StartTime: a.StartTime,
			EndTime:   a.EndTime,
		})
	}

	err := s.roomRepo.Create(room)
	if err != nil {
		return nil, err
	}

	return room, nil
}

// GetAvailableSlot implements [RoomService].
func (s *roomService) GetAvailableSlot(roomID uint, from time.Time, to time.Time) ([]TimeSlot, error) {
	if !from.Before(to) {
		return nil, ErrInvalidTimeSlot
	}
	room, err := s.roomRepo.GetByID(uint(roomID))
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	existingBookings, err := s.bookingRepo.List(&roomID, &from, &to)
	if err != nil {
		return nil, err
	}

	var availableSlots []TimeSlot

	for curr := from; curr.Before(to); curr = curr.AddDate(0, 0, 1) {
		dayOfWeek := int(curr.Weekday())

		for _, avail := range room.Availabilities {
			if avail.DayOfWeek != dayOfWeek {
				continue
			}

			startTime, _ := time.Parse("15:04:05", avail.StartTime)
			endTime, _ := time.Parse("15:04:05", avail.EndTime)

			slotStart := time.Date(curr.Year(), curr.Month(),
				curr.Day(), startTime.Hour(), startTime.Minute(),
				startTime.Second(), 0, curr.Location())

			slotEnd := time.Date(curr.Year(), curr.Month(),
				curr.Day(), endTime.Hour(), endTime.Minute(),
				endTime.Second(), 0, curr.Location())

			if slotStart.Before(from) {
				slotStart = from
			}

			if slotEnd.After(to) {
				slotEnd = to
			}

			if !slotStart.Before(slotEnd) {
				continue
			}

			if !isSlotBooked(slotStart, slotEnd, existingBookings) {
				availableSlots = append(availableSlots, TimeSlot{
					StartTime: slotStart,
					EndTime:   slotEnd,
				})
			}
		}
	}

	return availableSlots, nil
}

// GetRoomByID implements [RoomService].
func (s *roomService) GetRoomByID(roomID uint) (*models.Room, error) {
	room, err := s.roomRepo.GetByID(roomID)
	if err != nil {
		if errors.Is(err, ErrRoomNotFound) {
			return nil, ErrRoomNotFound
		}
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	return room, nil
}

// ListRooms implements [RoomService].
func (s *roomService) ListRooms(page int, limit int) ([]models.Room, int64, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	return s.roomRepo.List(offset, limit)
}

func isSlotBooked(start time.Time, end time.Time, bookings []models.Booking) bool {
	for _, b := range bookings {
		if b.Status == "cancelled" {
			continue
		}
		if (start.Before(b.EndTime)) && (end.After(b.StartTime)) {
			return true
		}
	}

	return false
}
