package services

import "errors"

var (
	ErrInvalidTime             = errors.New("Start Time Must Be Before End Time")
	ErrRoomNotFound            = errors.New("Room not Found")
	ErrBookingNotFound         = errors.New("Booking Not Found")
	ErrRoomNotAvailable        = errors.New("Room Not Available During These Hours")
	ErrRoomAlreadyBooked       = errors.New("Room Is Already Booked")
	ErrUnauthorizedCancel      = errors.New("You can Only Cancel Your Own Bookings")
	ErrOverlapDetectedByDB     = errors.New("booking overlap detected by database constraint")
	ErrBookingCancelTooLate    = errors.New("Cannot Cancel A Booking That Has Already Started")
	ErrInvalidTimeSlot         = errors.New("'from' time must be before 'to' time")
	ErrInvalidUserInput        = errors.New("invalid user input: name and valid email are required")
	ErrEmailAlreadyExists      = errors.New("a user with this email already exists")
	ErrInvalidDayOfWeek        = errors.New("day of week must be between 0 (Sunday) and 6 (Saturday)")
	ErrInvalidAvailabilityTime = errors.New("start time must be before end time and properly formatted (HH:MM:SS)")
)
