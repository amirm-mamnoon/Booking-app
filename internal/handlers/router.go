package handlers

import (
	"github.com/amirm-mamnoon/booking-app/internal/cache"
	"github.com/amirm-mamnoon/booking-app/internal/middleware"
	"github.com/amirm-mamnoon/booking-app/internal/services"
	"github.com/gin-gonic/gin"
)

func SetupRouter(
	userSvc services.UserService,
	roomSvc services.RoomService,
	roomAvailSvc services.RoomAvailabilityService,
	bookingSvc services.BookingService,
	validator middleware.TokenValidator,
	cache cache.CacheService,
) *gin.Engine {

	userHandler := NewUserHandler(userSvc)
	roomHandler := NewRoomHandler(roomSvc, cache)
	bookingHandler := NewBookingHandler(bookingSvc, cache)
	roomAvailHandler := NewRoomAvailabilityHandler(roomAvailSvc)

	router := gin.Default()

	api := router.Group("/api/v1")

	// PUBLIC ROUTES: No auth required
	public := api.Group("/")
	public.POST("/users", userHandler.CreateUser)
	public.GET("/rooms", roomHandler.ListRooms)
	public.GET("/rooms/:id", roomHandler.GetRoomByID)
	public.GET("/rooms/:id/slots", roomHandler.GetAvailableSlots)

	// PROTECTED ROUTES: Identity verified via middleware
	protected := api.Group("/")
	protected.Use(middleware.RequireAuth(validator))

	// User routes
	protected.GET("/users/me", userHandler.GetUserByID)

	// Room management (Needs identity, ideally admin later)
	protected.POST("/rooms", roomHandler.CreateRoom)
	protected.POST("/rooms/:id/availabilities", roomAvailHandler.AddAvailability)
	protected.DELETE("/rooms/:id/availabilities", roomAvailHandler.ClearRoomSchedule)
	protected.DELETE("/availabilities/:id", roomAvailHandler.RemoveAvailability)

	// Booking management
	protected.POST("/bookings", bookingHandler.CreateBooking)
	protected.DELETE("/bookings/:id", bookingHandler.CancelBooking)

	return router
}
