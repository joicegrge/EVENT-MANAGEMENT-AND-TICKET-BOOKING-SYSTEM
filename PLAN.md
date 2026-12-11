# Assessment 4 - Event Management & Ticket Booking System: Plan

Stack: Go + Gin + PostgreSQL + Ent ORM. Layered: Handler -> Service -> Repository -> Model.
**No goroutines/channels** (explicitly excluded). Overbooking is solved with DB transactions, not concurrency code.

## Target folder layout

```
Event-Management-and-Ticket-Booking-System/
  go.mod
  cmd/server/main.go            # wiring: DB -> repos -> services -> handlers -> router
  ent/schema/                   # YOU edit: venue.go, event.go, attendee.go, booking.go
  ent/...                       # GENERATED (never hand-edit)
  internal/
    config/config.go            # env vars (DB host, port, user, password, name)
    database/database.go        # ent.Open + client.Schema.Create (migration)
    model/                      # request/response DTOs + enums (statuses)
    apperr/errors.go            # ErrNotFound, ErrDuplicate, ErrValidation, ErrConflict, ErrSoldOut...
    repository/                 # interfaces + Ent implementations (ONLY place that touches ent)
    service/                    # interfaces + business rules (NO gin, NO ent queries)
    handler/                    # gin handlers, binding, writeError()
    router/router.go            # /api/v1 groups
  db/setup.sql                  # CREATE DATABASE + optional raw DDL for reference
  docs/er-diagram.md (+png)     # ER diagram
  postman/collection.json
  screenshots/
  README.md
```

## Data model (ER)

| Table | Columns | Rules |
|---|---|---|
| venues | id, name, address, max_capacity | name NOT NULL UNIQUE; max_capacity > 0 |
| events | id, name, description, event_date, start_time, end_time, total_capacity, available_tickets, status, venue_id(FK) | capacity > 0; 0 <= available <= total; end_time > start_time; status in (upcoming, ongoing, completed, cancelled); total_capacity <= venue.max_capacity (service rule) |
| attendees | id, name, email, phone, registered_at | email UNIQUE NOT NULL; registered_at DEFAULT now |
| bookings | id, attendee_id(FK), event_id(FK), num_tickets, booking_date, status | num_tickets > 0; status in (confirmed, cancelled) |

Relationships: Venue 1:N Event, Event 1:N Booking, Attendee 1:N Booking (Event M:N Attendee via Booking).
Indexes: events(event_date), events(status), events(name), bookings(event_id), bookings(attendee_id), unique attendees(email).

## Endpoints (all under /api/v1, JSON)

- Venues: POST/GET `/venues`, GET/PUT/DELETE `/venues/:id`
- Events: POST/GET `/events` (`?page&limit&search=&date=&status=`), GET/PUT/DELETE `/events/:id`
- Attendees: POST/GET `/attendees`, GET/PUT `/attendees/:id`, GET `/attendees/:id/bookings`
- Bookings: POST `/bookings`, GET `/bookings/:id`, PATCH/POST `/bookings/:id/cancel`, GET `/events/:id/bookings`
- Reports: `/events/upcoming`, `/events/available`, `/events/full`, `/events/ticket-summary` (tickets booked per event), `/attendees/max-bookers`

Status codes: 200, 201, 204, 400 (bad JSON/validation), 404, 409 (duplicate email / sold out / state conflict), 500.
One error format: `{"error":{"code":"...","message":"..."}}`.

## Booking logic (the hard part)

Inside ONE Ent transaction (`client.Tx(ctx)`):
1. Validate attendee and event exist; event not cancelled/completed.
2. Conditional atomic decrement: `UPDATE events SET available_tickets = available_tickets - N WHERE id = ? AND available_tickets >= N`
   (in Ent: `Event.Update().Where(event.ID(id), event.AvailableTicketsGTE(n)).AddAvailableTickets(-n).Save(ctx)` -> if 0 rows affected, return ErrNotEnoughTickets).
   This single statement is what prevents overbooking when many users book at once (row lock), without goroutines.
3. Insert booking (status = confirmed).
4. Commit; on any error rollback (`defer` + rollback helper).
Cancel: in a transaction, load booking, reject if already cancelled, set status = cancelled, `AddAvailableTickets(+N)`.

## Phases (we do one per prompt)

| # | Phase | Output | Done when |
|---|---|---|---|
| 0 | Setup | PostgreSQL running, `go mod init`, Gin + Ent + pq deps, folders, config | `go build ./...` ok, DB reachable |
| 1 | Ent schemas + generate + migration | 4 schema files, `go generate ./ent`, `client.Schema.Create` | tables appear in psql/pgAdmin with FKs, uniques, checks |
| 2 | Venues module | repo + service + handler + routes | full CRUD works in Postman |
| 3 | Attendees module | same, duplicate email -> 409, email validation | works in Postman |
| 4 | Events module | CRUD, venue check, capacity <= venue capacity, date/time validation, search + filter + pagination | works |
| 5 | Bookings + transactions | book, cancel, view, by attendee, by event, overbooking protection | works; sold-out -> 409 |
| 6 | Required queries | the 7 report endpoints using predicates + eager loading (`WithVenue`, `WithAttendee`, `WithEvent`) | works |
| 7 | Error handling polish | malformed JSON, wrong types, empty body, negative tickets, bad IDs | all give clean 400 messages |
| 8 | Docs and submission | README (setup + API docs), ER diagram, Postman collection, screenshots of success and failure calls | everything in submission checklist |

## Mapping to your training (so you can explain it in review)

- DB fundamentals deck: PK/FK/UNIQUE/CHECK/DEFAULT, 1:N and M:N, indexes, transactions (BEGIN/COMMIT/ROLLBACK), JOIN and GROUP BY (used for the required queries).
- Ent deck: schema as Go code (`Fields()`, `Edges()`), `go generate ./ent`, `ent.Open("postgres", ...)` + `client.Schema.Create`, predicates, `WithX()` eager loading, `client.Tx(ctx)`, hooks/mixins optional.
- Architecture deck: Handler -> Service -> Repository, calls only go down, interfaces between layers, service never imports gin, one `writeError()` mapping domain errors to HTTP codes, `errors.Is`.
- Gin deck: routes/groups (`/api/v1`), `ShouldBindJSON` + `binding:"required,email"`, `c.Param/Query`, httptest.
- Go Advanced deck: `%w` error wrapping, `errors.Is/As`, `context` as first parameter everywhere. (Skip worker pools/goroutines.)

## Notes / decisions to make

- Ent's `NotEmpty()`/`Positive()` are validated in Go, not DB constraints. The brief asks for CHECK constraints, so add them via `entsql.Annotation` / a small post-migration SQL step in `db/setup.sql` and mention it in the README.
- Ent edge FKs: use `field.Int("venue_id")` + `edge.From(...).Field("venue_id").Unique().Required()` as in the class.go slide.
- Event "status" can be stored (upcoming/ongoing/completed/cancelled); "upcoming events" query uses `event_date >= today AND status != cancelled`.
- Fully independent work is required: understand each file you submit, you may be asked to explain it.
