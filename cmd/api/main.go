package main

import (
	"log"

	"github.com/amirm-mamnoon/booking-app/internal/config"
	"github.com/amirm-mamnoon/booking-app/internal/handlers"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
	"github.com/amirm-mamnoon/booking-app/internal/services"
)

func main() {
	log.Println("=== Starting Booking API Server ===")

	// 1. Load Config & DB
	conf := config.LoadConfig()
	db := config.InitDB(conf)
	if db == nil {
		log.Fatal("Failed to initialize database")
	}

	// 2. Wire Repositories
	userRepo := repositories.NewUserRepository(db)
	roomRepo := repositories.NewRoomRepository(db)
	availRepo := repositories.NewRoomAvailabilityRepository(db)
	bookingRepo := repositories.NewBookingRepository(db)

	// 3. Wire Services
	userSvc := services.NewUserService(userRepo)
	roomSvc := services.NewRoomService(roomRepo, bookingRepo)
	availSvc := services.NewRoomAvailabilityService(availRepo)
	bookingSvc := services.NewBookingService(bookingRepo, roomRepo)

	// 4. Setup Gin Router
	router := handlers.SetupRouter(userSvc, roomSvc, availSvc, bookingSvc)

	// 5. Start Server
	port := ":8080" // Later, pull this from config.AppPort
	log.Printf("Server is running on http://localhost%s\n", port)

	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
