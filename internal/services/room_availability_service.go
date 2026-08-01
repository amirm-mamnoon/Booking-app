package services

import (
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
)

type CreateAvailabilityInput struct {
	RoomID    uint   `json:"room_id"`
	DayOfWeek int    `json:"day_of_week"`
	StartTime string `json:"start_time"` // e.g., "09:00:00"
	EndTime   string `json:"end_time"`   // e.g., "17:00:00"
}

type RoomAvailabilityService interface {
	AddAvailability(input CreateAvailabilityInput) (*models.RoomAvailability, error)
	GetRoomSchedule(roomID uint) ([]models.RoomAvailability, error)
	RemoveAvailability(id uint) error
	ClearRoomSchedule(roomID uint) error
}

type roomAvailabilityService struct {
	availRepo repositories.RoomAvailabilityRepository
}

func NewRoomAvailabilityService(availRepo repositories.RoomAvailabilityRepository) RoomAvailabilityService {
	return &roomAvailabilityService{
		availRepo: availRepo,
	}
}

func (s *roomAvailabilityService) AddAvailability(input CreateAvailabilityInput) (*models.RoomAvailability, error) {
	// 1. Validate Day
	if input.DayOfWeek < 0 || input.DayOfWeek > 6 {
		return nil, ErrInvalidDayOfWeek
	}

	// 2. Validate Time formats and logic
	startTime, errStart := time.Parse("15:04:05", input.StartTime)
	endTime, errEnd := time.Parse("15:04:05", input.EndTime)

	if errStart != nil || errEnd != nil || !startTime.Before(endTime) {
		return nil, ErrInvalidAvailabilityTime
	}

	// 3. Create record
	avail := &models.RoomAvailability{
		RoomID:    input.RoomID,
		DayOfWeek: input.DayOfWeek,
		StartTime: input.StartTime,
		EndTime:   input.EndTime,
	}

	err := s.availRepo.Create(avail)
	if err != nil {
		return nil, err
	}

	return avail, nil
}

func (s *roomAvailabilityService) GetRoomSchedule(roomID uint) ([]models.RoomAvailability, error) {
	return s.availRepo.GetByRoomID(roomID)
}

func (s *roomAvailabilityService) RemoveAvailability(id uint) error {
	return s.availRepo.Delete(id)
}

func (s *roomAvailabilityService) ClearRoomSchedule(roomID uint) error {
	return s.availRepo.DeleteByRoomID(roomID)
}
