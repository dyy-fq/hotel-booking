# Hotel Booking API

A REST API for hotel bookings with room availability, guest management, and booking lifecycle. Built with Go, Gin, and SQLite.

## Prerequisites

- Go 1.21+
- GCC (required for SQLite via cgo)
- [swag](https://github.com/swaggo/swag) CLI (for Swagger doc generation)

Install swag:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

## Getting Started

### 1. Install Dependencies

```bash
go mod tidy
```

### 2. Generate Swagger Docs

```bash
make swagger
```

### 3. Run the Server

```bash
make run
```

The server starts on `http://localhost:8080`. On first run, it automatically seeds the database with 8 hotels, 28 rooms, and 90 days of availability data.

### 4. Verify

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## Authentication

All `/v1/*` endpoints require an API key in the `X-API-Key` header.

Default keys (configured in `config.yaml`):

| Key | Name |
|-----|------|
| `sk_test_hotel_demo_123` | demo |
| `sk_test_hotel_admin_456` | admin |

Example:

```bash
curl -H "X-API-Key: sk_test_hotel_demo_123" http://localhost:8080/v1/hotels
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/v1/hotels` | List all hotels (supports `?city=` and `?rating=` filters) |
| GET | `/v1/hotels/:id` | Get hotel details |
| GET | `/v1/hotels/:id/rooms` | Get rooms for a hotel |
| GET | `/v1/hotels/:id/availability` | Get hotel availability (`?check_in=&check_out=`) |
| GET | `/v1/rooms/:id` | Get room details |
| POST | `/v1/bookings` | Create a booking |
| GET | `/v1/bookings/:id` | Get booking by ID |
| GET | `/v1/bookings/confirm/:no` | Get booking by confirmation number |
| DELETE | `/v1/bookings/:id` | Cancel a booking |
| POST | `/v1/guests` | Register a new guest |
| GET | `/v1/guests/:id` | Get guest profile |
| GET | `/v1/guests/:id/bookings` | Get guest booking history |

## Usage Examples

### List Hotels

```bash
curl -H "X-API-Key: sk_test_hotel_demo_123" http://localhost:8080/v1/hotels
```

### Filter by City

```bash
curl -H "X-API-Key: sk_test_hotel_demo_123" "http://localhost:8080/v1/hotels?city=Paris"
```

### Check Availability

```bash
curl -H "X-API-Key: sk_test_hotel_demo_123" \
  "http://localhost:8080/v1/hotels/h-001-paris/availability?check_in=2025-01-15&check_out=2025-01-18"
```

### Register a Guest

```bash
curl -X POST -H "X-API-Key: sk_test_hotel_demo_123" \
  -H "Content-Type: application/json" \
  -d '{"first_name":"John","last_name":"Doe","email":"john@example.com","phone":"+1234567890"}' \
  http://localhost:8080/v1/guests
```

### Create a Booking

```bash
curl -X POST -H "X-API-Key: sk_test_hotel_demo_123" \
  -H "Content-Type: application/json" \
  -d '{"guest_id":"<guest-id>","room_id":"r-001-paris-s1","check_in":"2025-01-15","check_out":"2025-01-18"}' \
  http://localhost:8080/v1/bookings
```

### Cancel a Booking

```bash
curl -X DELETE -H "X-API-Key: sk_test_hotel_demo_123" \
  http://localhost:8080/v1/bookings/<booking-id>
```

## Swagger UI

When the server is running, browse the interactive API docs at:

```
http://localhost:8080/swagger/index.html
```

The raw OpenAPI spec is available at:

```
http://localhost:8080/openapi.json
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make run` | Start the server |
| `make swagger` | Regenerate Swagger docs |
| `make build` | Build binary (generates swagger first) |
| `make seed` | Run standalone seed command |
| `make clean` | Remove database and generated docs |

## Configuration

All settings are in `config.yaml`:

```yaml
server:
  port: 8080
  base_path: /v1
  mode: debug          # debug or release

auth:
  enabled: true
  header: X-API-Key
  keys:
    - key: sk_test_hotel_demo_123
      name: demo
    - key: sk_test_hotel_admin_456
      name: admin

database:
  path: ./hotel.db
  seed_on_empty: true
  seed_dir: ./seed/

swagger:
  enabled: true
```

## Project Structure

```
.
├── main.go                  # Entry point and router setup
├── config.yaml              # Application configuration
├── Makefile                 # Build targets
├── cmd/seed/main.go         # Standalone seed command
├── config/config.go         # Viper config loader
├── docs/                    # Generated Swagger files
├── seed/                    # SQL schema and seed data
│   ├── 001_schema.sql
│   ├── 002_hotels.sql
│   ├── 003_rooms.sql
│   └── 004_availability.sql
└── internal/
    ├── db/                  # Database connection and migration
    ├── handler/             # HTTP handlers (Gin)
    ├── middleware/          # Auth and request ID middleware
    ├── model/               # Domain models and DTOs
    ├── repository/          # Data access layer
    └── service/             # Business logic
```

## Tech Stack

- **Framework**: [Gin](https://github.com/gin-gonic/gin)
- **Database**: SQLite via [go-sqlite3](https://github.com/mattn/go-sqlite3) + [sqlx](https://github.com/jmoiron/sqlx)
- **Config**: [Viper](https://github.com/spf13/viper)
- **Docs**: [swaggo/swag](https://github.com/swaggo/swag)
- **IDs**: [google/uuid](https://github.com/google/uuid)
