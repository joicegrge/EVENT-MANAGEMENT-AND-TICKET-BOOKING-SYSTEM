# ER Diagram

Render this on GitHub, or paste it into https://mermaid.live.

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

**Many-to-many:** an attendee can book many events and an event has many attendees. The `bookings` table is the join table, and it also stores its own data (tickets, date, status).
