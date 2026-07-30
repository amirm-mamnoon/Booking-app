#!/usr/bin/env bash
#
# Meeting Room Booking API - HTTP smoke test
# ===========================================
#
# Exercises every route wired up in internal/handlers/router.go: users,
# rooms, room availabilities, and bookings - happy paths, validation
# errors, and not-found cases.
#
# NOT covered on purpose (per request): overlapping/duplicate bookings and
# any kind of concurrency/race testing. That logic isn't finished yet, so
# hammering it here would just produce noise.
#
# Prerequisites:
#   - `docker-compose up -d` (Postgres + Redis)
#   - `go run ./cmd/api` running and listening on :8080
#   - `jq` installed (used to pretty-print responses and pull IDs out of
#     them so later calls can chain off earlier ones)
#   - GNU `date` (this script uses `date -d`, i.e. Ubuntu/Debian/most Linux;
#     on macOS you'd need `gdate` from coreutils instead)
#
# Usage:
#   chmod +x smoke_test_api.sh
#   BASE_URL=http://localhost:8080/api/v1 ./smoke_test_api.sh
#
# A few calls below are flagged "KNOWN BUG" - those are routes where the
# handler reads the wrong parameter (path vs query, or the wrong param
# name), so the call will predictably return an error even though the
# request itself is well-formed. They're left in on purpose so you see the
# real behavior instead of a script that quietly routes around it.

set -uo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080/api/v1}"
RESP_FILE="$(mktemp)"
trap 'rm -f "$RESP_FILE"' EXIT

if ! command -v jq >/dev/null 2>&1; then
  echo "This script needs 'jq' to parse responses and chain IDs between calls."
  echo "Install it (e.g. 'sudo apt install jq') and re-run."
  exit 1
fi

TS="$(date +%s)"

# Next Monday, so booking tests always land on a future date regardless of
# when this script is run. Availabilities are seeded for Monday/Tuesday.
BOOKING_DATE="$(date -d 'next monday' +%Y-%m-%d)"
IN_HOURS_START="${BOOKING_DATE}T10:00:00Z"
IN_HOURS_END="${BOOKING_DATE}T11:00:00Z"
OUT_OF_HOURS_START="${BOOKING_DATE}T06:00:00Z"
OUT_OF_HOURS_END="${BOOKING_DATE}T07:00:00Z"
SLOTS_FROM="${BOOKING_DATE}T00:00:00Z"
SLOTS_TO="$(date -d "${BOOKING_DATE} +7 days" +%Y-%m-%d)T00:00:00Z"

section() {
  echo
  echo "=============================================================="
  echo "  $1"
  echo "=============================================================="
}

# run <description> <curl args...>
# Fires the curl call, writes the body to $RESP_FILE, and prints the
# HTTP status + pretty-printed body. Use `jq -r '...' "$RESP_FILE"`
# right after a call to pull an id out for later use.
run() {
  local desc="$1"; shift
  echo
  echo "--- ${desc}"
  local status
  status=$(curl -sS -m 10 -o "$RESP_FILE" -w '%{http_code}' "$@")
  echo "HTTP ${status}"
  jq . "$RESP_FILE" 2>/dev/null || cat "$RESP_FILE"
}

# ==============================================================
# USERS
# ==============================================================
section "USERS"

run "Create user (valid)" \
  -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Amir Test\",\"email\":\"amir.${TS}@example.com\"}"
USER_ID=$(jq -r '.data.id' "$RESP_FILE")
USER_EMAIL=$(jq -r '.data.email' "$RESP_FILE")

run "Create user (missing name/email -> expect 400)" \
  -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"","email":""}'

run "Create user (malformed email -> expect 400)" \
  -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Bad Email","email":"not-an-email"}'

run "Create user (duplicate email -> expect 400)" \
  -X POST "$BASE_URL/users" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Duplicate\",\"email\":\"${USER_EMAIL}\"}"

run "Get user by id (existing -> expect 200)" \
  -X GET "$BASE_URL/users/${USER_ID}"

run "Get user by id (nonexistent -> expect 404)" \
  -X GET "$BASE_URL/users/9999999"

run "Get user by id (non-numeric id -> expect 400)" \
  -X GET "$BASE_URL/users/not-a-number"

run "KNOWN BUG - Get user by email (?email=...) -> expect 200, will likely be 400
    (GetUserByEmail reads c.Param(\"email\") but the route /users has no
    :email path segment and this is sent as a query string, so the param
    is always empty)" \
  -X GET "$BASE_URL/users?email=${USER_EMAIL}"

# ==============================================================
# ROOMS
# ==============================================================
section "ROOMS"

ROOM_PAYLOAD=$(cat <<EOF
{
  "name": "Smoke Test Room ${TS}",
  "capacity": 8,
  "location": "Floor 3, East Wing",
  "description": "Created by smoke_test_api.sh",
  "availabilities": [
    {"day_of_week": 1, "start_time": "09:00:00", "end_time": "17:00:00"},
    {"day_of_week": 2, "start_time": "09:00:00", "end_time": "17:00:00"}
  ]
}
EOF
)

run "Create room (valid, with Mon/Tue availability)" \
  -X POST "$BASE_URL/rooms" \
  -H "Content-Type: application/json" \
  -d "$ROOM_PAYLOAD"
ROOM_ID=$(jq -r '.data.id' "$RESP_FILE")

run "Create room (blank name / zero capacity -> expect 400)" \
  -X POST "$BASE_URL/rooms" \
  -H "Content-Type: application/json" \
  -d '{"name":"","capacity":0}'

run "List rooms (page=1&limit=10 -> expect 200)" \
  -X GET "$BASE_URL/rooms?page=1&limit=10"

run "Get room by id (existing -> expect 200)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}"

run "Get room by id (nonexistent -> expect 404)" \
  -X GET "$BASE_URL/rooms/9999999"

run "Get room by id (non-numeric id -> expect 400)" \
  -X GET "$BASE_URL/rooms/not-a-number"

run "Available slots BEFORE any booking (expect the full Mon/Tue windows)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/slots?from=${SLOTS_FROM}&to=${SLOTS_TO}"

run "Available slots (missing from/to -> expect 400)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/slots"

run "Available slots (badly formatted from/to -> expect 400)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/slots?from=not-a-date&to=also-not-a-date"

# ==============================================================
# ROOM AVAILABILITIES
# ==============================================================
section "ROOM AVAILABILITIES"

run "Add availability (valid Wednesday window)" \
  -X POST "$BASE_URL/rooms/${ROOM_ID}/availabilities" \
  -H "Content-Type: application/json" \
  -d '{"day_of_week":3,"start_time":"10:00:00","end_time":"16:00:00"}'
AVAILABILITY_ID=$(jq -r '.data.id' "$RESP_FILE")

run "Add availability (day_of_week out of range -> expect 400)" \
  -X POST "$BASE_URL/rooms/${ROOM_ID}/availabilities" \
  -H "Content-Type: application/json" \
  -d '{"day_of_week":9,"start_time":"10:00:00","end_time":"16:00:00"}'

run "Add availability (end before start -> expect 400)" \
  -X POST "$BASE_URL/rooms/${ROOM_ID}/availabilities" \
  -H "Content-Type: application/json" \
  -d '{"day_of_week":3,"start_time":"16:00:00","end_time":"10:00:00"}'

run "Get room schedule (expect 3 windows: Mon, Tue, Wed)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/availabilities"

run "Remove one availability window (the Wednesday one)" \
  -X DELETE "$BASE_URL/availabilities/${AVAILABILITY_ID}"

run "Get room schedule again (expect 2 windows: Mon, Tue)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/availabilities"

# ==============================================================
# BOOKINGS
# ==============================================================
section "BOOKINGS"

# Note: the request body tag on RoomID is `json:"Room_id"` (capital R) -
# Go's encoding/json falls back to a case-insensitive match, so plain
# lowercase "room_id" below still binds correctly; it's a cosmetic typo,
# not a functional bug.
run "Create booking (valid, ${BOOKING_DATE} 10:00-11:00, inside availability)" \
  -X POST "$BASE_URL/bookings" \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":${USER_ID},\"room_id\":${ROOM_ID},\"start_time\":\"${IN_HOURS_START}\",\"end_time\":\"${IN_HOURS_END}\"}"
BOOKING_ID=$(jq -r '.data.id' "$RESP_FILE")

run "Create booking (outside declared hours -> expect 400)" \
  -X POST "$BASE_URL/bookings" \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":${USER_ID},\"room_id\":${ROOM_ID},\"start_time\":\"${OUT_OF_HOURS_START}\",\"end_time\":\"${OUT_OF_HOURS_END}\"}"

run "Create booking (end before start -> expect 400)" \
  -X POST "$BASE_URL/bookings" \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":${USER_ID},\"room_id\":${ROOM_ID},\"start_time\":\"${IN_HOURS_END}\",\"end_time\":\"${IN_HOURS_START}\"}"

run "Create booking (missing fields -> expect 400)" \
  -X POST "$BASE_URL/bookings" \
  -H "Content-Type: application/json" \
  -d '{}'

run "Create booking (malformed JSON body -> expect 400)" \
  -X POST "$BASE_URL/bookings" \
  -H "Content-Type: application/json" \
  -d '{not valid json'

run "Create booking for a nonexistent room -> expect 404, watch for 500
    (CreateBooking's handler only special-cases ErrRoomAlreadyBooked /
    ErrRoomNotAvailable / ErrInvalidTime; a not-found room falls through
    to the generic 500 branch instead of a 404)" \
  -X POST "$BASE_URL/bookings" \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":${USER_ID},\"room_id\":9999999,\"start_time\":\"${IN_HOURS_START}\",\"end_time\":\"${IN_HOURS_END}\"}"

run "Get booking by id (existing -> expect 200)" \
  -X GET "$BASE_URL/bookings/${BOOKING_ID}"

run "Get booking by id (nonexistent -> expect 404)" \
  -X GET "$BASE_URL/bookings/9999999"

run "List bookings for room (?room_id=... -> expect 200)" \
  -X GET "$BASE_URL/bookings?room_id=${ROOM_ID}"

run "List bookings (missing room_id -> expect 400)" \
  -X GET "$BASE_URL/bookings"

run "KNOWN BUG - Get a user's bookings -> expect 200, will likely be 400
    (route is /users/:id/bookings but the handler reads c.Param(\"user_id\"),
    which doesn't exist on this route - the path param is named :id)" \
  -X GET "$BASE_URL/users/${USER_ID}/bookings"

run "KNOWN BUG - Cancel booking, wrong user (?user_id=...) -> expect 403, will likely be 401
    (CancelBooking reads c.Param(\"user_id\") for the requester, but the
    route /bookings/:id has no :user_id segment - it's sent as a query
    param instead, so this always looks 'missing' to the handler)" \
  -X DELETE "$BASE_URL/bookings/${BOOKING_ID}?user_id=$((USER_ID + 1))"

run "KNOWN BUG - Cancel booking, correct user (?user_id=...) -> expect 200, will likely be 401 (same issue as above)" \
  -X DELETE "$BASE_URL/bookings/${BOOKING_ID}?user_id=${USER_ID}"

run "Cancel booking (non-numeric id -> expect 400)" \
  -X DELETE "$BASE_URL/bookings/not-a-number?user_id=${USER_ID}"

# ==============================================================
# ROOMS - slots after a booking exists
# ==============================================================
section "ROOMS - available slots AFTER booking"

run "Available slots AFTER booking (expect Monday's window minus 10:00-11:00,
    but see the KNOWN BUG above - if cancellation never actually went
    through, the 10:00-11:00 slot may still show as unavailable/booked)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/slots?from=${SLOTS_FROM}&to=${SLOTS_TO}"

# ==============================================================
# ROOM AVAILABILITIES - cleanup (run last: this removes Mon/Tue too)
# ==============================================================
section "ROOM AVAILABILITIES - clear schedule (cleanup)"

run "Clear the room's entire schedule" \
  -X DELETE "$BASE_URL/rooms/${ROOM_ID}/availabilities"

run "Get room schedule after clearing (expect an empty list)" \
  -X GET "$BASE_URL/rooms/${ROOM_ID}/availabilities"

# ==============================================================
section "SUMMARY"
echo "user_id:          ${USER_ID}"
echo "room_id:          ${ROOM_ID}"
echo "availability_id:  ${AVAILABILITY_ID} (deleted mid-script)"
echo "booking_id:       ${BOOKING_ID}"
echo
echo "Lines above marked 'KNOWN BUG' are expected to show a different"
echo "status code than the one requested - that's the point of this run,"
echo "not a mistake in the script."