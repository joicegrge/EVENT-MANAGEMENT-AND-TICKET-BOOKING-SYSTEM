# Event Management & Ticket Booking System

A REST API backend written in Go. It manages venues, events, attendees and ticket bookings, and stores everything in PostgreSQL through the Ent ORM.

- **Stack:** Go, Gin, PostgreSQL, Ent ORM
- **Architecture:** layered (Handler → Service → Repository → Model), with interfaces between layers
- **Scope:** REST API only (no frontend). Goroutines and channels are not used.

## Project structure

```
cmd/server/          entry point: wiring of all layers
ent/schema/          Ent schemas (EDITED by hand): venue, event, attendee, booking
ent/                 generated Ent code (created by `go generate ./ent`, never edit by hand)
internal/config/     environment-based configuration
internal/database/   connection + automatic migration
internal/apperr/     domain errors (not found, duplicate, validation, conflict)
internal/model/      request/response shapes shared by the layers
internal/repository/ the ONLY layer that uses Ent (database queries and transactions)
internal/service/    business rules (no Gin, no Ent)
internal/handler/    HTTP only: bind input, call service, write JSON
internal/router/     route registration under /api/v1
db/setup.sql         creates the database
postman/             Postman collection for manual testing
docs/                ER diagram
```

## Setup

### 1. Prerequisites
- Go 1.25 or newer
- PostgreSQL (tested with pgAdmin)

### 2. Create the database
In pgAdmin, open the Query Tool on the `postgres` database and run:
```sql
CREATE DATABASE event_booking;
```

### 3. Configure environment variables

| Variable | Default | Meaning |
|---|---|---|
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | database user |
| `DB_PASSWORD` | `postgres` | database password (set your own) |
| `DB_NAME` | `event_booking` | database name |
| `SERVER_PORT` | `8080` | HTTP port |

PowerShell example:
```powershell
$env:DB_PASSWORD="yourpassword"
```

### 4. Generate Ent code and install dependencies
```powershell
go get entgo.io/ent
go generate ./ent
go mod tidy
```

### 5. Run the server
```powershell
go run ./cmd/server
```
On start, the server connects to PostgreSQL and creates or updates the tables from `ent/schema` (automatic migration). Check it with `GET http://localhost:8080/health`.

## Database design

### ER diagram

```mermaid
erDiagram
    VENUES ||--o{ EVENTS : "hosts (1:N)"
    EVENTS ||--o{ BOOKINGS : "has (1:N)"
    ATTENDEES ||--o{ BOOKINGS : "makes (1:N)"

    VENUES {
        int id PK
        string name UK "NOT NULL, unique"
        string address "NOT NULL"
        int max_capacity "CHECK > 0"
    }

    EVENTS {
        int id PK
        string name "NOT NULL"
        text description
        date event_date "NOT NULL"
        string start_time "HH:MM"
        string end_time "HH:MM, CHECK end > start"
        int venue_id FK "NOT NULL, references venues"
        int total_capacity "CHECK > 0"
        int available_tickets "CHECK 0..total"
        enum status "upcoming, ongoing, completed, cancelled"
    }

    ATTENDEES {
        int id PK
        string name "NOT NULL"
        string email UK "NOT NULL, unique"
        string phone "NOT NULL"
        timestamp registered_at "NOT NULL, default now"
    }

    BOOKINGS {
        int id PK
        int attendee_id FK "NOT NULL, references attendees"
        int event_id FK "NOT NULL, references events"
        int num_tickets "CHECK > 0"
        timestamp booking_date "NOT NULL, default now"
        enum status "confirmed, cancelled"
    }
```

An attendee can book many events and an event has many attendees, so `bookings` is the join table. It also stores the tickets, date and status of each booking.

### Tables and constraints

- **Primary keys** on every table.
- **Foreign keys:** `events.venue_id → venues`, `bookings.event_id → events`, `bookings.attendee_id → attendees`.
- **UNIQUE:** venue name, attendee email.
- **CHECK constraints:** venue capacity > 0, event capacity > 0, `0 ≤ available_tickets ≤ total_capacity`, `end_time > start_time`, booking tickets > 0.
- **Indexes:** event date, status, name and venue; booking attendee, event and status.

Ent's `Positive()` and `NotEmpty()` run in Go. The CHECK constraints are added in the schema through `entsql.Annotation`, so they also exist in the database.

## Booking and overbooking protection

Booking and cancelling each run in a **single database transaction**:

1. **Book:** the event row is updated with `available_tickets = available_tickets - N WHERE available_tickets >= N`. If that matches no row, the request fails with 409 and nothing is written. Postgres locks the event row during the update, so two users booking the last seat cannot both succeed. The booking row is then inserted in the same transaction.
2. **Cancel:** the booking is changed from `confirmed` to `cancelled` only if it was still confirmed (so tickets can't be returned twice), and the tickets go back to the event. Both steps are in one transaction.

If any step fails, the transaction is rolled back.

## API documentation

Base URL: `http://localhost:8080/api/v1`. All bodies are JSON.

### Error format
Every error uses the same shape:
```json
{ "error": { "code": "NOT_FOUND", "message": "venue with id 999 not found" } }
```

| HTTP status | Code | When |
|---|---|---|
| 400 | `VALIDATION_FAILED` | missing or invalid field, malformed JSON, wrong type, bad id |
| 404 | `NOT_FOUND` | the resource (or route) does not exist |
| 405 | `METHOD_NOT_ALLOWED` | route exists, method does not |
| 409 | `DUPLICATE` / `CONFLICT` | duplicate email or name, sold out, venue still has events, and similar |
| 500 | `INTERNAL_ERROR` | unexpected server error (details are logged, not shown) |

### Pagination
List endpoints accept `?page=1&limit=10` (limit max 100). They return:
```json
{ "data": [...], "page": 1, "limit": 10, "total": 25, "total_pages": 3 }
```

### Health
| Method | Path | Response |
|---|---|---|
| GET | `/health` | `200 {"status":"ok","database":"up"}` |

### Venues
| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/venues` | 201 | body: `name`, `address`, `max_capacity` |
| GET | `/venues` | 200 | `?search=` matches name |
| GET | `/venues/:id` | 200 | |
| PUT | `/venues/:id` | 200 | cannot lower capacity below an existing event's capacity (409) |
| DELETE | `/venues/:id` | 204 | 409 if the venue still has events |

### Attendees
| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/attendees` | 201 | body: `name`, `email`, `phone`; email must be unique (409) |
| GET | `/attendees` | 200 | `?search=` matches name or email |
| GET | `/attendees/:id` | 200 | |
| PUT | `/attendees/:id` | 200 | email stays unique |
| GET | `/attendees/:id/bookings` | 200 | bookings made by this attendee (paged: `?page=&limit=`) |

### Events
| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/events` | 201 | body: `name`, `description`, `event_date` (YYYY-MM-DD), `start_time`, `end_time` (HH:MM), `venue_id`, `total_capacity`, optional `status`. Date must not be in the past; capacity ≤ venue capacity |
| GET | `/events` | 200 | filters: `search`, `date`, `date_from`, `date_to`, `status`, `venue_id` |
| GET | `/events/:id` | 200 | |
| PUT | `/events/:id` | 200 | cannot set capacity below tickets already booked (409) |
| DELETE | `/events/:id` | 204 | 409 while confirmed bookings exist |
| GET | `/events/:id/bookings` | 200 | bookings for this event (paged: `?page=&limit=`) |

### Bookings
| Method | Path | Success | Notes |
|---|---|---|---|
| POST | `/bookings` | 201 | body: `attendee_id`, `event_id`, `num_tickets`; 400 if an id does not exist; 409 if sold out or not enough tickets |
| GET | `/bookings/:id` | 200 | |
| POST | `/bookings/:id/cancel` | 200 | returns the tickets to the event; 409 if already cancelled |

### Reports (required queries)
| Method | Path | Returns |
|---|---|---|
| GET | `/events/upcoming` | events from today on with status `upcoming` (paged) |
| GET | `/events/available` | upcoming events with at least one ticket left (paged) |
| GET | `/events/full` | events with zero tickets left (paged) |
| GET | `/events/ticket-summary` | total confirmed tickets booked for each event |
| GET | `/attendees/max-bookers` | attendee(s) with the most confirmed tickets |

## Testing

1. Import [postman/collection.json](postman/collection.json) into Postman.
2. Set the collection variable `base_url` to `http://localhost:8080/api/v1`.
3. Run the requests in folder order: Venues, Attendees, Events, Bookings, Reports.

Each folder contains both successful and failed requests, so the screenshots can show both.

### Testing concurrent bookings

The Postman collection sends one request at a time, so it does not test the overbooking protection under load. To test it, create an event with a small number of tickets (for example 3), then send 10 `POST /bookings` requests for 1 ticket each at the same time, using a load tool such as `hey`, `ab` or a Postman collection run with parallel iterations.

Expected result: exactly 3 requests return `201 Created`, the other 7 return `409 Conflict`, and the event's `available_tickets` ends at 0. Any other result means the transaction or the conditional update is not working.

## Notes
- Event IDs and booking IDs in the Postman collection assume a fresh database. If IDs differ, edit the collection variables.
- Event dates must be today or later when created.

## Submission checklist

| Item | Where |
|---|---|
| Go source code | `cmd/`, `internal/` |
| Ent schemas and generated code | `ent/schema/` and `ent/` |
| PostgreSQL setup | `db/setup.sql` |
| Database migrations | `db/migrations/001_init.sql` (SQL schema, mirrors the Ent schemas). The app also applies the schema automatically at startup (`internal/database/database.go`) |
| README with setup and API docs | This file |
| ER diagram | [docs/er-diagram.md](docs/er-diagram.md) |
| Postman collection | [postman/collection.json](postman/collection.json) |
| Screenshots of successful and failed requests | `screenshots/` folder, numbered in the order they were run |
