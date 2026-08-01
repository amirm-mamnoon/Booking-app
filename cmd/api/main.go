package main

import (
	"context"
	"log"

	"github.com/amirm-mamnoon/booking-app/internal/cache"
	"github.com/amirm-mamnoon/booking-app/internal/config"
	"github.com/amirm-mamnoon/booking-app/internal/handlers"
	"github.com/amirm-mamnoon/booking-app/internal/middleware"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
	"github.com/amirm-mamnoon/booking-app/internal/services"
	"github.com/redis/go-redis/v9"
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

	// 4. Instantiate the validator
	// For this take-home task, I'll map successful auth to User ID 1
	apiKey := config.GetString("API_KEY", "")
	if apiKey == "" {
		log.Println("WARNING: API_KEY not set, using default dev key")
		apiKey = "SUPER-SECRETLY-SECRET-API-KEY"
	}

	validator := middleware.NewTokenValidator(apiKey, 1)

	redisHost := config.GetString("REDIS_HOST", "localhost:6379")

	redisPassword := config.GetString("REDIS_PASSWORD", "redis")

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisHost,
		Password: redisPassword,
		DB:       0,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Successfully connected to Redis!")

	cacheSvc := cache.NewRedisCache(rdb)

	// 5. Setup Gin Router
	router := handlers.SetupRouter(userSvc, roomSvc, availSvc, bookingSvc, validator, cacheSvc)

	// 6. Start Server
	port := ":8080" // Later, pull this from config.AppPort
	log.Printf("Server is running on http://localhost%s\n", port)

	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
