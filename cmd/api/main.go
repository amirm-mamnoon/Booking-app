package main

// This file is a manual smoke-test harness, NOT the real application entrypoint yet.
// It wires up config -> repositories -> services and exercises every service method
// (happy paths + the validation/business-rule error paths) so you can eyeball the
// behavior before building the HTTP layer.
//
// Read the log output for these markers:
//   [ OK ]  - call behaved as expected
//   [FAIL]  - call succeeded when it should have errored (or vice versa)
//   [WARN]  - call errored, but with a different error than expected (often means
//             two "not found" sentinel errors in different packages have the same
//             message but aren't errors.Is-equal - worth unifying before the HTTP layer)
//
// Safe to re-run: a timestamp suffix is used for unique emails/room names.

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/amirm-mamnoon/booking-app/internal/config"
	"github.com/amirm-mamnoon/booking-app/internal/repositories"
	"github.com/amirm-mamnoon/booking-app/internal/services"
)

func main() {
	log.Println("=== Booking App - Service Layer Smoke Test ===")

	log.Println("\n[SETUP] Loading configuration...")
	conf := config.LoadConfig()

	log.Println("[SETUP] Initializing database (runs AutoMigrate)...")
	db := config.InitDB(conf)
	if db == nil {
		log.Fatal("Failed to initialize database")
	}

	log.Println("[SETUP] Wiring repositories...")
	userRepo := repositories.NewUserRepository(db)
	roomRepo := repositories.NewRoomRepository(db)
	availRepo := repositories.NewRoomAvailabilityRepository(db)
	bookingRepo := repositories.NewBookingRepository(db)

	log.Println("[SETUP] Wiring services...")
	userSvc := services.NewUserService(userRepo)
	roomSvc := services.NewRoomService(roomRepo, bookingRepo)
	availSvc := services.NewRoomAvailabilityService(availRepo)
	bookingSvc := services.NewBookingService(bookingRepo, roomRepo)

	suffix := time.Now().Format("150405")

	// -----------------------------------------------------------------
	// 1. USER SERVICE
	// -----------------------------------------------------------------
	section("USER SERVICE")

	user, err := userSvc.CreateUser(services.CreateUserInput{
		Name:  "Amir M",
		Email: fmt.Sprintf("amir.%s@example.com", suffix),
	})
	check("CreateUser (valid input)", err)
	if user != nil {
		log.Printf("       -> created user ID=%d Name=%s Email=%s\n", user.ID, user.Name, user.Email)
	}

	_, err = userSvc.CreateUser(services.CreateUserInput{Name: "", Email: ""})
	expectErrIs("CreateUser (empty name/email should be rejected)", err, services.ErrInvalidUserInput)

	_, err = userSvc.CreateUser(services.CreateUserInput{Name: "Bad Email", Email: "not-an-email"})
	expectErrIs("CreateUser (malformed email should be rejected)", err, services.ErrInvalidUserInput)

	if user != nil {
		_, err = userSvc.CreateUser(services.CreateUserInput{Name: "Duplicate", Email: user.Email})
		expectErrIs("CreateUser (duplicate email should be rejected)", err, services.ErrEmailAlreadyExists)

		fetched, err := userSvc.GetUserByID(user.ID)
		check("GetUserByID (existing user)", err)
		if fetched != nil {
			log.Printf("       -> fetched user ID=%d Name=%s\n", fetched.ID, fetched.Name)
		}

		byEmail, err := userSvc.GetUserByEmail(user.Email)
		check("GetUserByEmail (existing user)", err)
		if byEmail != nil {
			log.Printf("       -> fetched by email, ID=%d\n", byEmail.ID)
		}
	}

	_, err = userSvc.GetUserByID(9_999_999)
	expectErrIs("GetUserByID (nonexistent id should 404)", err, repositories.ErrUserNotFound)

	// -----------------------------------------------------------------
	// 2. ROOM SERVICE
	// -----------------------------------------------------------------
	section("ROOM SERVICE")

	room, err := roomSvc.Create(services.CreateRoomInput{
		Name:        fmt.Sprintf("Boardroom Alpha %s", suffix),
		Capacity:    12,
		Location:    "Floor 2, West Wing",
		Description: "Main executive boardroom with projector",
		Availabilities: []services.AvailabilityInput{
			{DayOfWeek: 1, StartTime: "09:00:00", EndTime: "17:00:00"}, // Monday
			{DayOfWeek: 2, StartTime: "09:00:00", EndTime: "17:00:00"}, // Tuesday
		},
	})
	check("Create room (valid input, with inline availabilities)", err)
	if room != nil {
		log.Printf("       -> created room ID=%d Name=%s (%d availabilities)\n", room.ID, room.Name, len(room.Availabilities))
	}

	_, err = roomSvc.Create(services.CreateRoomInput{Name: "", Capacity: 0})
	expectErrIs("Create room (blank name / zero capacity should be rejected)", err, services.ErrInvalidCreateRoomInput)

	if room != nil {
		fetchedRoom, err := roomSvc.GetRoomByID(int(room.ID))
		check("GetRoomByID (existing room)", err)
		if fetchedRoom != nil {
			log.Printf("       -> fetched room ID=%d with %d availabilities\n", fetchedRoom.ID, len(fetchedRoom.Availabilities))
		}
	}

	_, err = roomSvc.GetRoomByID(9_999_999)
	expectErrIs("GetRoomByID (nonexistent id should 404)", err, repositories.ErrRoomNotFound)

	rooms, total, err := roomSvc.ListRooms(1, 10)
	check("ListRooms (page=1, limit=10)", err)
	log.Printf("       -> total rooms=%d, returned this page=%d\n", total, len(rooms))

	// -----------------------------------------------------------------
	// 3. ROOM AVAILABILITY SERVICE
	// -----------------------------------------------------------------
	section("ROOM AVAILABILITY SERVICE")

	if room != nil {
		avail, err := availSvc.AddAvailability(services.CreateAvailabilityInput{
			RoomID:    room.ID,
			DayOfWeek: 3, // Wednesday
			StartTime: "10:00:00",
			EndTime:   "16:00:00",
		})
		check("AddAvailability (valid window)", err)
		if avail != nil {
			log.Printf("       -> added availability ID=%d for room %d\n", avail.ID, avail.RoomID)
		}

		_, err = availSvc.AddAvailability(services.CreateAvailabilityInput{
			RoomID: room.ID, DayOfWeek: 9, StartTime: "10:00:00", EndTime: "16:00:00",
		})
		expectErrIs("AddAvailability (day_of_week out of range should be rejected)", err, services.ErrInvalidDayOfWeek)

		_, err = availSvc.AddAvailability(services.CreateAvailabilityInput{
			RoomID: room.ID, DayOfWeek: 3, StartTime: "16:00:00", EndTime: "10:00:00",
		})
		expectErrIs("AddAvailability (end before start should be rejected)", err, services.ErrInvalidAvailabilityTime)

		schedule, err := availSvc.GetRoomSchedule(room.ID)
		check("GetRoomSchedule", err)
		log.Printf("       -> room %d now has %d availability window(s)\n", room.ID, len(schedule))

		if avail != nil {
			err = availSvc.RemoveAvailability(avail.ID)
			check("RemoveAvailability (the one we just added)", err)
		}
	}

	// -----------------------------------------------------------------
	// 4. BOOKING SERVICE
	// -----------------------------------------------------------------
	section("BOOKING SERVICE")

	var firstBooking *bookingResult
	monday := nextWeekday(time.Monday)

	if user != nil && room != nil {
		start := time.Date(monday.Year(), monday.Month(), monday.Day(), 10, 0, 0, 0, time.UTC)
		end := start.Add(1 * time.Hour)

		booking, err := bookingSvc.Create(user.ID, room.ID, start, end)
		check("Create booking (10:00-11:00 Monday, inside availability)", err)
		if booking != nil {
			log.Printf("       -> booking ID=%d room=%d %s -> %s\n", booking.ID, booking.RoomID, booking.StartTime.Format(time.Kitchen), booking.EndTime.Format(time.Kitchen))
			firstBooking = &bookingResult{id: booking.ID, start: start, end: end}
		}

		_, err = bookingSvc.Create(user.ID, room.ID, start, end)
		expectErrIs("Create booking (exact duplicate of an existing booking should be rejected)", err, services.ErrRoomAlreadyBooked)

		_, err = bookingSvc.Create(user.ID, room.ID, start.Add(30*time.Minute), end.Add(30*time.Minute))
		expectErrIs("Create booking (10:30-11:30 partially overlaps should be rejected)", err, services.ErrRoomAlreadyBooked)

		backToBackStart := end
		backToBackEnd := end.Add(1 * time.Hour)
		_, err = bookingSvc.Create(user.ID, room.ID, backToBackStart, backToBackEnd)
		check("Create booking (11:00-12:00, back-to-back, should be allowed)", err)

		outsideStart := time.Date(monday.Year(), monday.Month(), monday.Day(), 6, 0, 0, 0, time.UTC)
		_, err = bookingSvc.Create(user.ID, room.ID, outsideStart, outsideStart.Add(1*time.Hour))
		expectErrIs("Create booking (06:00 Monday, outside declared hours should be rejected)", err, services.ErrRoomNotAvailable)

		_, err = bookingSvc.Create(user.ID, room.ID, start, start)
		expectErrIs("Create booking (end == start should be rejected)", err, services.ErrInvalidTime)
	}

	if firstBooking != nil {
		fetched, err := bookingSvc.GetBookingByID(firstBooking.id)
		check("GetBookingByID (existing booking)", err)
		if fetched != nil {
			log.Printf("       -> fetched booking ID=%d status=%s\n", fetched.ID, fetched.Status)
		}

		userBookings, err := bookingSvc.GetUserBookings(user.ID)
		check("GetUserBookings", err)
		log.Printf("       -> user %d has %d booking(s)\n", user.ID, len(userBookings))

		roomID := room.ID
		roomBookings, err := bookingSvc.GetRoomBookings(services.BookingFilter{RoomID: &roomID})
		check("GetRoomBookings (filtered by room_id)", err)
		log.Printf("       -> room %d has %d booking(s)\n", roomID, len(roomBookings))

		err = bookingSvc.CancelBooking(firstBooking.id, user.ID+1)
		expectErrIs("CancelBooking (wrong user should be rejected)", err, services.ErrUnauthorizedCancel)

		err = bookingSvc.CancelBooking(firstBooking.id, user.ID)
		check("CancelBooking (correct, future-dated booking)", err)

		cancelled, err := bookingSvc.GetBookingByID(firstBooking.id)
		if err == nil && cancelled != nil {
			log.Printf("       -> booking %d status is now %q\n", cancelled.ID, cancelled.Status)
		}

		err = bookingSvc.CancelBooking(9_999_999, user.ID)
		expectErrIs("CancelBooking (nonexistent booking should be rejected)", err, services.ErrBookingNotFound)
	}

	// -----------------------------------------------------------------
	// 5. AVAILABLE SLOTS (GetAvailableSlot)
	// -----------------------------------------------------------------
	// NOTE: room_service.go's GetAvailableSlot has a `for curr := from; curr.Before(to);
	// curr.AddDate(0, 0, 1)` loop - the post-statement's return value is discarded, so
	// `curr` is never advanced. If that's still the case, this call will spin forever,
	// so it's run on a goroutine with a hard timeout instead of being called inline.
	// -----------------------------------------------------------------
	section("AVAILABLE SLOTS (GetAvailableSlot)")

	if room != nil {
		from := monday
		to := monday.AddDate(0, 0, 7)

		type slotOutcome struct {
			slots []services.TimeSlot
			err   error
		}
		resultCh := make(chan slotOutcome, 1)

		go func() {
			slots, err := roomSvc.GetAvailableSlot(room.ID, from, to)
			resultCh <- slotOutcome{slots: slots, err: err}
		}()

		select {
		case res := <-resultCh:
			check("GetAvailableSlot (one week window)", res.err)
			log.Printf("       -> found %d available slot(s)\n", len(res.slots))
			for _, s := range res.slots {
				log.Printf("          * %s -> %s\n", s.StartTime.Format(time.RFC3339), s.EndTime.Format(time.RFC3339))
			}
		case <-time.After(3 * time.Second):
			log.Println("  [WARN] GetAvailableSlot (one week window) -> did not return within 3s.")
			log.Println("         This matches the suspected infinite-loop bug in the curr.AddDate(...) line -")
			log.Println("         the goroutine is left running in the background; the program will continue.")
		}
	}

	log.Println("\n=== Smoke test complete ===")
}

type bookingResult struct {
	id    uint
	start time.Time
	end   time.Time
}

func section(title string) {
	log.Printf("\n----- %s -----\n", title)
}

// check logs a call that is expected to succeed.
func check(label string, err error) {
	if err != nil {
		log.Printf("  [FAIL] %-70s -> unexpected error: %v\n", label, err)
		return
	}
	log.Printf("  [ OK ] %s\n", label)
}

// expectErrIs logs a call that is expected to fail with a specific sentinel error.
func expectErrIs(label string, err error, target error) {
	switch {
	case err == nil:
		log.Printf("  [FAIL] %-70s -> expected error %q, got nil\n", label, target)
	case errors.Is(err, target):
		log.Printf("  [ OK ] %s -> got expected error: %v\n", label, err)
	default:
		log.Printf("  [WARN] %-70s -> got a different error than expected\n", label)
		log.Printf("           expected: %v\n", target)
		log.Printf("           got:      %v\n", err)
	}
}

// nextWeekday returns midnight UTC of the next strictly-future occurrence of the
// given weekday (so booking start times are always ahead of time.Now()).
func nextWeekday(target time.Weekday) time.Time {
	now := time.Now().UTC()
	daysUntil := (int(target) - int(now.Weekday()) + 7) % 7
	if daysUntil == 0 {
		daysUntil = 7
	}
	next := now.AddDate(0, 0, daysUntil)
	return time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, time.UTC)
}
