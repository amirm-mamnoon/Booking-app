package handlers

import (
	"github.com/amirm-mamnoon/booking-app/internal/services"
	"github.com/gin-gonic/gin"
)

func SetupRouter(
	userSvc services.UserService,
	roomSvc services.RoomService,
	roomAvailSvc services.RoomAvailabilityService,
	bookingSvc services.BookingService,
) *gin.Engine {

	router := gin.Default()

	userHandler := NewUserHandler(userSvc)
	roomHandler := NewRoomHandler(roomSvc)
	bookingHandler := NewBookingHandler(bookingSvc)
	roomAvailHandler := NewRoomAvailabilityHandler(roomAvailSvc)

	api := router.Group("/api/v1")
	{
		// Users
		api.POST("/users", userHandler.CreateUser)
		api.GET("/users/:id", userHandler.GetUserByID)
		api.GET("/users", userHandler.GetUserByEmail) // using query parameter ?email=...

		// Rooms
		api.POST("/rooms", roomHandler.CreateRoom)
		api.GET("/rooms", roomHandler.ListRooms)
		api.GET("/rooms/:id", roomHandler.GetRoomByID)
		api.GET("rooms/:id/slots", roomHandler.GetAvailableSlots)

		// Room Availabilities
		api.POST("/rooms/:id/availabilities", roomAvailHandler.AddAvailability)
		api.GET("/rooms/:id/availabilities", roomAvailHandler.GetRoomSchedule)
		api.DELETE("/rooms/:id/availabilities", roomAvailHandler.ClearRoomSchedule)
		api.DELETE("/availabilities/:id", roomAvailHandler.RemoveAvailability)

		// Bookings
		api.POST("/bookings", bookingHandler.CreateBooking)
		api.GET("/bookings/:id", bookingHandler.GetBookingByID)
		api.GET("/bookings", bookingHandler.GetRoomBookings) // using query parameter ?room_id=...
		api.GET("/users/:id/bookings", bookingHandler.GetUserBookings)
		api.DELETE("/bookings/:id", bookingHandler.CancelBooking)
	}

	return router
}
