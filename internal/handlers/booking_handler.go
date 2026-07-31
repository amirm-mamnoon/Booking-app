package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/cache"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
	"github.com/amirm-mamnoon/booking-app/internal/services"
	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	bookingSvc services.BookingService
	cache      cache.CacheService
}

func NewBookingHandler(bookingSvc services.BookingService, cache cache.CacheService) *BookingHandler {
	return &BookingHandler{
		bookingSvc: bookingSvc,
		cache:      cache,
	}
}

type CreateBookingRequest struct {
	RoomID    uint      `json:"Room_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required"`
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	var req CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request body or time format"})
		log.Printf("Error400: %v\n", err)
		return
	}

	value, exists := c.Get("authUserID")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized user, action forbidden"})
		return
	}
	userIdParam := value.(string)
	userID, err := strconv.ParseUint(userIdParam, 10, 64)

	booking, err := h.bookingSvc.Create(
		uint(userID),
		req.RoomID,
		req.StartTime,
		req.EndTime,
	)
	if err != nil {

		// known business logic errors
		if (errors.Is(err, services.ErrRoomAlreadyBooked)) ||
			errors.Is(err, services.ErrRoomNotAvailable) ||
			errors.Is(err, services.ErrInvalidTime) ||
			errors.Is(err, services.ErrOverlapDetectedByDB) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			log.Printf("Error400: %v\n", err)
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
		log.Printf("Error500: %v", err)
		return
	}

	prefix := fmt.Sprintf("room_slots:%d:", req.RoomID)
	if err := h.cache.DeleteByPrefix(c.Request.Context(), prefix); err != nil {
		log.Printf("Warning: Failed to invalidate cache for prefix %s: %v", prefix, err)
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Booking created successfully",
		"data":    booking,
	})
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	bookingIdParam := c.Param("id")
	bookingID, err := strconv.ParseUint(bookingIdParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID parameter"})
		return
	}

	value, exists := c.Get("authUserID")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized user, action forbidden"})
		return
	}
	userIdParam := value.(string)
	userID, err := strconv.ParseUint(userIdParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id query parameter is required and must be a number"})
		return
	}

	booking, err := h.bookingSvc.GetBookingByID(uint(bookingID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	err = h.bookingSvc.CancelBooking(uint(bookingID), uint(userID))
	if err != nil {
		if errors.Is(err, repositories.ErrBookingNotFound) || errors.Is(err, services.ErrBookingNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
			return
		}
		if errors.Is(err, services.ErrUnauthorizedCancel) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel booking"})
		return
	}

	prefix := fmt.Sprintf("room_slots:%d:", booking.RoomID)
	if err := h.cache.DeleteByPrefix(c.Request.Context(), prefix); err != nil {
		log.Printf("Warning: Failed to invalidate cache for prefix %s: %v", prefix, err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking canceled successfully"})
}

func (h *BookingHandler) GetBookingByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid booking ID parameter"})
		return
	}

	booking, err := h.bookingSvc.GetBookingByID(uint(id))
	if err != nil {
		if errors.Is(err, repositories.ErrBookingNotFound) || errors.Is(err, services.ErrBookingNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": booking})
}

func (h *BookingHandler) GetUserBookings(c *gin.Context) {
	userIDParam := c.Param("id")
	userID, err := strconv.ParseUint(userIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID parameter"})
		return
	}

	bookings, err := h.bookingSvc.GetUserBookings(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch user bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": bookings})
}

func (h *BookingHandler) GetRoomBookings(c *gin.Context) {
	roomIDParam := c.Query("room_id")

	if roomIDParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room_id query parameter is required"})
		return
	}

	roomID, err := strconv.ParseUint(roomIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room_id query parameter"})
		return
	}

	uintRoomID := uint(roomID)
	filter := services.BookingFilter{
		RoomID: &uintRoomID,
	}

	bookings, err := h.bookingSvc.GetRoomBookings(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch room bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": bookings})
}
