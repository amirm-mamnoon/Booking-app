package repositories

import (
	"errors"
)

var (
	ErrUserNotFound    = errors.New("User not found")
	ErrRoomNotFound    = errors.New("Room not found")
	ErrBookingNotFound = errors.New("Booking Not Found")
)
