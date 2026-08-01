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
	public := api.Group("/")
	protected := api.Group("/")
	protected.Use(middleware.RequireAuth(validator))

	public.POST("/users", userHandler.CreateUser)
	public.GET("/rooms", roomHandler.ListRooms)
	public.GET("/rooms/:id", roomHandler.GetRoomByID)
	public.GET("/rooms/:id/slots", roomHandler.GetAvailableSlots)
	public.GET("/rooms/:id/availabilities", roomAvailHandler.GetRoomSchedule)

	protected.GET("/users/me", userHandler.GetUserByID)

	protected.POST("/rooms", roomHandler.CreateRoom)
	protected.POST("/rooms/:id/availabilities", roomAvailHandler.AddAvailability)
	protected.DELETE("/rooms/:id/availabilities", roomAvailHandler.ClearRoomSchedule)
	protected.DELETE("/availabilities/:id", roomAvailHandler.RemoveAvailability)

	protected.POST("/bookings", bookingHandler.CreateBooking)
	protected.DELETE("/bookings/:id", bookingHandler.CancelBooking)

	protected.GET("/bookings", bookingHandler.GetRoomBookings)

	return router
}
