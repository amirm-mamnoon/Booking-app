# Meeting Room Booking Service

A backend service for registering meeting rooms with weekly availability
windows, browsing rooms, and booking a room for a specific time slot —
built in Go with Gin, GORM, PostgreSQL, and Redis.

# Note:
This **README** file is completely written by AI in opinionated way: my opinion

## Tech stack

| Component        | Choice                                   |
|------------------|-------------------------------------------|
| Language         | Go 1.25                                   |
| Web framework    | Gin                                       |
| ORM              | GORM                                      |
| Database         | PostgreSQL 17 (+ `btree_gist` extension)  |
| Cache            | Redis 7                                   |
| Containerization | Docker + docker-compose                   |
| Auth             | Static API key, `Authorization: Bearer <key>` |

## How to run it

```bash
# from the repo root
docker-compose up -d --build
```

The repo includes a `.env` file with sane local-dev defaults for all the
variables `docker-compose.yml` needs, so this one command is all it takes —
no extra flags required.

This brings up three containers:

- `booking-app-db` — Postgres, with a healthcheck (`pg_isready`)
- `booking-app-redis` — Redis, password-protected, with a healthcheck (`redis-cli ping`)
- `booking-app-api` — the Go service, waits on both healthchecks before starting

The API listens on **`http://localhost:8080`**, all routes are under the
**`/api/v1`** prefix, and the schema is created automatically on startup via
`GORM AutoMigrate` plus one raw-SQL migration for the exclusion constraint
described below — there is no separate migration step to run by hand.

To tear everything down (including volumes):

```bash
docker-compose down -v
```

### Environment variables

| Variable          | Purpose                                   | Default (see `.env`)        |
|-------------------|--------------------------------------------|------------------------------|
| `DB_HOST`         | Postgres host                              | `db` (container network)     |
| `DB_PORT`         | Postgres port                               | `5432`                       |
| `POSTGRES_USER`   | Postgres user                               | `postgres`                   |
| `POSTGRES_PASSWORD` | Postgres password                        | `secret`                     |
| `POSTGRES_DB`     | Database name                               | `booking-db`                 |
| `SSL_MODE`        | Postgres SSL mode                           | `disable`                    |
| `REDIS_HOST`      | Redis host:port                             | `redis:6379`                 |
| `REDIS_PASSWORD`  | Redis password                              | `redis`                      |
| `API_KEY`         | Static bearer token accepted by the API     | `SUPER-SECRETLY-SECRET-API-KEY` |

None of these are hardcoded in the source — `internal/config` reads them all
via `os.LookupEnv` with sane local-dev fallbacks so the binary can also be run
directly with `go run ./cmd/api` against a local Postgres/Redis.

## Authentication

This is a take-home task, so auth is intentionally minimal: a single static
API key is checked via `Authorization: Bearer <API_KEY>` on all
"protected" write routes. A successful check maps to a fixed mock user
(`user_id = 1`) — there's no user login flow, since the task only asked for
"simple auth (API key or JWT) to associate bookings with a user" as a bonus,
not a full identity system.

## API endpoints

| Method | Path                                | Auth | Notes |
|--------|--------------------------------------|------|-------|
| POST   | `/api/v1/users`                      | –    | Create user |
| GET    | `/api/v1/users/me`                   | ✅   | Current authenticated user |
| GET    | `/api/v1/rooms`                      | –    | List rooms, paginated + cached |
| GET    | `/api/v1/rooms/:id`                  | –    | Room detail, includes availabilities |
| GET    | `/api/v1/rooms/:id/availabilities`   | –    | Room's weekly availability windows |
| GET    | `/api/v1/rooms/:id/slots?from=&to=`  | –    | Available slots in a date range, cached |
| POST   | `/api/v1/rooms`                      | ✅   | Create room (+ initial availabilities) |
| POST   | `/api/v1/rooms/:id/availabilities`   | ✅   | Add one availability window |
| DELETE | `/api/v1/rooms/:id/availabilities`   | ✅   | Clear a room's entire schedule |
| DELETE | `/api/v1/availabilities/:id`         | ✅   | Remove a single availability window |
| POST   | `/api/v1/bookings`                   | ✅   | Create a booking |
| GET    | `/api/v1/bookings?room_id=&from=&to=`| –    | List/filter bookings |
| DELETE | `/api/v1/bookings/:id`               | ✅   | Cancel a booking (only by its owner, before it starts) |

**Deviations from the suggested paths in the task PDF**, both intentional:
- Everything is namespaced under `/api/v1` rather than `/api`, for future
  versioning.
- Slots are served from `/rooms/:id/slots` rather than
  `/rooms/:id/availability`, to keep it visually distinct from
  `/rooms/:id/availabilities` (the raw weekly rule set) versus the computed,
  booking-aware list of open slots.
- Pagination uses `?page=&limit=` rather than `?page=&page_size=`.

`curl` examples for every endpoint above are in [`smokeTest.sh`](./smokeTest.sh),
which doubles as a runnable integration/smoke test against a live stack.

## Data model

```
users            rooms                  room_availabilities        bookings
-----            -----                  -------------------        --------
id               id                     id                          id
name             name (unique)          room_id  -> rooms.id        room_id  -> rooms.id
email (unique)   capacity               day_of_week (0-6)           user_id  -> users.id
                 location               start_time ("HH:MM:SS")     start_time (timestamptz)
                 description            end_time   ("HH:MM:SS")     end_time   (timestamptz)
                                                                     status ("confirmed"/"cancelled")
```

**Availability is modeled as a recurring weekly rule**, not a flat list of
explicit date/time ranges: each `room_availabilities` row says "this room is
open on weekday *N*, from *start* to *end*, every week." This was chosen over
a flat/explicit-slot model because:

- It matches how meeting rooms are actually managed in practice ("open
  9–5 on weekdays") without needing to pre-generate rows far into the future.
- It directly satisfies the task's bonus requirement for recurring
  availability instead of flat date ranges, at no extra modeling cost over
  the simpler version.
- Computing actual open slots for a date range is then a matter of walking
  each day in the range, matching it to the rule for that weekday, and
  subtracting any existing bookings — done in
  `RoomService.GetAvailableSlot`.

The trade-off is that "one-off" exceptions (e.g. "closed this one Friday for
maintenance") aren't representable without extending the model — noted under
**What I'd do differently** below.

**Indexes/constraints worth calling out:**
- `bookings(room_id, start_time, end_time)` has a composite index
  (`idx_room_dates`) to keep the overlap check and the exclusion constraint
  cheap.
- `rooms.name` and `users.email` are unique-indexed.
- Foreign keys cascade appropriately (deleting a room cascades to its
  availabilities and bookings; a user being removed sets their bookings'
  `user_id` to null rather than deleting booking history).

## Preventing double-booking under concurrency

A naive "check for overlaps, then insert" is a classic TOCTOU race: two
concurrent requests can both pass the overlap check before either commits.
This service closes that race with a **database-enforced exclusion
constraint**, not just an application-level check, so the guarantee holds
regardless of how many API instances are running concurrently:

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE bookings
  ADD CONSTRAINT no_overlapping_bookings
  EXCLUDE USING gist (
    room_id WITH =,
    tstzrange(start_time, end_time) WITH &&
  )
  WHERE (status != 'cancelled');
```

This tells Postgres: *for the same `room_id`, no two non-cancelled bookings
may have overlapping time ranges* — enforced atomically at insert time, at
the storage layer, independent of any race in application code.

The request flow is:

1. **Application-level check first** (`BookingService.Create`): validate
   `start < end`, confirm the room exists and the requested window falls
   inside a declared availability rule, then query for overlapping
   non-cancelled bookings and reject with a `400` if any exist. This gives
   fast, friendly error messages for the common case.
2. **Database constraint as the actual safety net**: the `INSERT` is
   attempted regardless. If two requests raced past step 1 simultaneously,
   Postgres itself will reject the second `INSERT` with SQLSTATE `23P01`
   (`exclusion_violation`), which the service catches and maps to a clear
   `400 Bad Request` (`ErrOverlapDetectedByDB`) rather than surfacing a raw
   database error.

This was verified directly: firing 5 simultaneous booking requests for the
identical room/time slot results in exactly one `201 Created` and four
conflict responses, with no duplicate rows ever landing in the table.

Back-to-back bookings (one ending exactly when the next starts) are
intentionally allowed — the overlap check uses half-open interval semantics
(`start < other.end AND end > other.start`), so `10:00–11:00` and
`11:00–12:00` do not conflict.

## Redis caching strategy

**What's cached:**
- **Available slots** (`GET /rooms/:id/slots`) — computing slots requires
  reading the room, its availability rules, and every existing booking in
  the range, which is the most expensive read in the API and also the one
  most worth caching, since room schedules are read far more often than
  they're written.

**Cache key design:**
```
room_slots:<room_id>:<from RFC3339>:<to RFC3339>
```
Keying on the exact requested range (rather than, say, caching per-day and
stitching ranges together) keeps the implementation simple at the cost of
lower hit rates for oddly-shaped or highly variable date ranges — an
acceptable trade-off given the 90-day max range enforced by the handler and
the short TTL below.

- **TTL:** 5 minutes. Short enough that a missed invalidation (a bug, not
  the intended path) self-heals quickly; long enough to meaningfully reduce
  load for a read-heavy endpoint.

**Invalidation strategy:** rather than trying to compute and update exactly
which cached ranges are now stale (hard to do correctly, since a single new
booking can invalidate many overlapping cached ranges), the service deletes
**every cached range for that room** on any write that can change its
availability picture:

- `POST /bookings` (successful creation)
- `DELETE /bookings/:id` (successful cancellation)

Both call `cache.DeleteByPrefix(ctx, "room_slots:<room_id>:")`, which uses a
non-blocking `SCAN` (not `KEYS`) to find and delete all matching keys
regardless of their exact `from`/`to` suffix. This trades a slightly higher
cache-miss rate right after a write for a correctness guarantee that's easy
to reason about: **no stale slot data can ever be served after a booking
changes**, because the invalidation isn't range-arithmetic-dependent.

Cache writes and invalidations are treated as best-effort: if a Redis
`Set`/`DeleteByPrefix` call fails, the request still succeeds and a warning
is logged rather than failing the booking — availability data should never
be blocked by a caching layer being temporarily unavailable.

*(Room listing (`GET /rooms`) is not currently cached — see below.)*

## Concurrency safety, once more

To be explicit about what's actually guaranteed: **the exclusion constraint,
not the application-level check, is what makes double-booking impossible**.
The application check exists purely for good error messages on the common,
non-racing case; it is never trusted alone.

## What I'd do differently with more time

- **One-off availability exceptions.** The weekly-recurrence model can't
  express "closed this specific Friday" without either a separate
  exceptions table or falling back to explicit date-ranges for edge cases.
  I'd add a small `room_availability_exceptions(room_id, date, is_closed)`
  table and check it alongside the weekly rule when computing slots.
- **Cache the room list too**, not just slots — `GET /rooms` is read-heavy
  and currently hits Postgres on every call. I scoped caching to slots first
  since that's the more expensive query, but room listing is a natural
  second target, invalidated on room create/update.
- **Return `409 Conflict`** instead of `400` for a detected double-booking —
  more semantically correct than reusing `400` for both "your request is
  malformed" and "your request conflicts with existing state."
- **Proper structured (JSON) logging** — currently relying on Gin's default
  request logger, which satisfies the letter of "request logging middleware
  is enough" but I'd reach for something like `zerolog` for real use.
- **Graceful shutdown** — `main.go` currently calls `router.Run(port)`
  directly; I'd switch to an explicit `http.Server` with `Shutdown(ctx)` on
  `SIGTERM`/`SIGINT` so in-flight requests aren't dropped on redeploys.
- **JWT-based auth per user** instead of a single shared static API key, so
  multiple real users could authenticate independently rather than all
  requests mapping to one mock user id.
- **OpenAPI/Swagger spec** generated from the handlers, as a more
  discoverable alternative to reading `smokeTest.sh`.
- **Unit Tests**: Unfortunately I didn't get to write unit tests for the project,
   If I had time, I'd write unit tests at least for booking service.
