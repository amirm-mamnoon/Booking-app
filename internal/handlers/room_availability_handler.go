package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/amirm-mamnoon/booking-app/internal/models"
	"github.com/amirm-mamnoon/booking-app/internal/services"
	"github.com/gin-gonic/gin"
)

type RoomAvailabilityHandler struct {
	availSvc services.RoomAvailabilityService
}

func NewRoomAvailabilityHandler(availSvc services.RoomAvailabilityService) *RoomAvailabilityHandler {
	return &RoomAvailabilityHandler{
		availSvc: availSvc,
	}
}

func (h *RoomAvailabilityHandler) AddAvailability(c *gin.Context) {
	roomIDParam := c.Param("id")
	roomID, err := strconv.ParseUint(roomIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID parameter"})
		return
	}

	var input services.CreateAvailabilityInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		log.Printf("Error400: %v\n", err)
		return
	}

	input.RoomID = uint(roomID)

	avail, err := h.availSvc.AddAvailability(input)
	if err != nil {
		if errors.Is(err, services.ErrInvalidDayOfWeek) || errors.Is(err, services.ErrInvalidAvailabilityTime) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			log.Printf("Error400: %v\n", err)
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		log.Printf("Error500: %v\n", err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Availability window added successfully",
		"data":    avail,
	})
}

func (h *RoomAvailabilityHandler) GetRoomSchedule(c *gin.Context) {
	roomIDParam := c.Param("id")
	roomID, err := strconv.ParseUint(roomIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID parameter"})
		return
	}

	schedule, err := h.availSvc.GetRoomSchedule(uint(roomID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to fetch room schedule"})
		log.Printf("Error500: %v\n", err)
		return
	}

	if schedule == nil {
		schedule = []models.RoomAvailability{}
	}

	c.JSON(http.StatusOK, gin.H{"data": schedule})
}

func (h *RoomAvailabilityHandler) RemoveAvailability(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid availability ID parameter"})
		return
	}

	err = h.availSvc.RemoveAvailability(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove availability window"})
		log.Printf("Error500: %v\n", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Availability window removed successfully"})
}

func (h *RoomAvailabilityHandler) ClearRoomSchedule(c *gin.Context) {
	roomIDParam := c.Param("id")
	roomID, err := strconv.ParseUint(roomIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID parameter"})
		return
	}

	err = h.availSvc.ClearRoomSchedule(uint(roomID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear room schedule"})
		log.Printf("Error500: %v\n", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Room schedule cleared successfully"})
}
