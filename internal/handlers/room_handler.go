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

type RoomHandler struct {
	roomSvc services.RoomService
	cache   cache.CacheService
}

func NewRoomHandler(roomSvc services.RoomService, cache cache.CacheService) *RoomHandler {
	return &RoomHandler{
		roomSvc: roomSvc,
		cache:   cache,
	}
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var createRoomInput services.CreateRoomInput
	if err := c.ShouldBindJSON(&createRoomInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		log.Printf("Error400: %v\n", err)
		return
	}

	room, err := h.roomSvc.Create(createRoomInput)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCreateRoomInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			log.Printf("Error400: %v\n", err)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		log.Printf("Error500: %v\n", err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "room created successfully",
		"data":    room,
	})
}

func (h *RoomHandler) GetRoomByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID parameter"})
		log.Printf("Error400: %v\n", err)
		return
	}

	room, err := h.roomSvc.GetRoomByID(uint(id))
	if err != nil {
		if errors.Is(err, repositories.ErrRoomNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			log.Printf("Error404: %v\n", err)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		log.Printf("Error500: %v\n", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": room})
}

func (h *RoomHandler) ListRooms(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	rooms, total, err := h.roomSvc.ListRooms(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch rooms"})
		log.Printf("Error500: %v\n", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": rooms,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

func (h *RoomHandler) GetAvailableSlots(c *gin.Context) {
	idParam := c.Param("id")
	roomID, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID parameter"})
		return
	}

	fromStr := c.Query("from")
	toStr := c.Query("to")

	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Both 'from' and 'to' query parameters are required"})
		return
	}

	from, errFrom := time.Parse(time.RFC3339, fromStr)
	to, errTO := time.Parse(time.RFC3339, toStr)

	if errFrom != nil || errTO != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Both 'from' and 'to' query parameters are required (RFC3339 format)"})
		return
	}

	const maxSlotRangeDays = 90
	if to.Sub(from) > maxSlotRangeDays*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date range too large; maximum is 90 days"})
		log.Printf("Error400: Date range requested exceeded maximum limit\n")
		return
	}

	cacheKey := fmt.Sprintf("room_slots:%d:%s:%s", roomID, from.Format(time.RFC3339), to.Format(time.RFC3339))
	var slots []services.TimeSlot

	if err := h.cache.Get(c.Request.Context(), cacheKey, &slots); err == nil {
		c.JSON(http.StatusOK, gin.H{"data": slots})
		return
	}

	slots, err = h.roomSvc.GetAvailableSlot(uint(roomID), from, to)
	if err != nil {
		if errors.Is(err, services.ErrInvalidTimeSlot) || err.Error() == "Invalid time slot" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			log.Printf("Error400: %v\n", err)
			return
		}

		if errors.Is(err, repositories.ErrRoomNotFound) || err.Error() == "Room not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
			log.Printf("Error404: %v\n", err)
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate available slots"})
		log.Printf("Error500: %v\n", err)
		return
	}

	if slots == nil {
		slots = []services.TimeSlot{}
	}

	if err := h.cache.Set(c.Request.Context(), cacheKey, slots, time.Minute*5); err != nil {
		log.Printf("Warning: Failed to set cache for key: %s, err: %v\n", cacheKey, err)
	}

	c.JSON(http.StatusOK, gin.H{"data": slots})
}
