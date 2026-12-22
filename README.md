# Hotel Booking API — Go + Echo

A production-ready REST API for hotel booking built with **Go**, **Echo**, **GORM**, and **JWT** authentication.

## Features

- 🔐 JWT authentication (register / login / me)
- 🏨 Hotel CRUD (admin) + public listing with filters (city, country, price, rating)
- 🛏️ Room management + **availability search** for date ranges
- 📅 Booking lifecycle: `pending → confirmed → completed / cancelled`
- 💳 Mock payment gateway (swap for Stripe / PayPal / SSLCommerz)
- ⭐ Reviews with automatic hotel rating recalculation
- 👮 Role-based access control (guest / admin)
- 📊 Admin stats endpoint
- 🗄️ SQLite for dev, PostgreSQL for prod (switch via `DB_DRIVER`)
- ✅ Input validation, structured JSON responses, pagination

## Quick Start

```bash
# 1. Copy env
cp .env.example .env

# 2. Install deps
go mod tidy

# 3. Run
go run cmd/server/main.go
```

The server starts on `http://localhost:8080`. On first run it seeds:

- **Admin** — `admin@hotel.local` / `admin123`
- **Guest** — `guest@hotel.local` / `guest123`
- 3 hotels + 6 rooms

## API Endpoints

### Auth

| Method | Path                    | Auth | Description          |
| ------ | ----------------------- | ---- | -------------------- |
| POST   | `/api/v1/auth/register` | —    | Register a new guest |
| POST   | `/api/v1/auth/login`    | —    | Login and get JWT    |
| GET    | `/api/v1/auth/me`       | ✅   | Current user         |

### Hotels

| Method | Path                         | Auth     | Description                                                                                |
| ------ | ---------------------------- | -------- | ------------------------------------------------------------------------------------------ |
| GET    | `/api/v1/hotels`             | —        | List with filters (`city`, `country`, `min_price`, `max_price`, `rating`, `page`, `limit`) |
| GET    | `/api/v1/hotels/:id`         | —        | Hotel detail (with rooms)                                                                  |
| GET    | `/api/v1/hotels/:id/rooms`   | —        | Rooms of a hotel                                                                           |
| GET    | `/api/v1/hotels/:id/reviews` | —        | Reviews of a hotel                                                                         |
| POST   | `/api/v1/admin/hotels`       | 🔒 admin | Create hotel                                                                               |
| PUT    | `/api/v1/admin/hotels/:id`   | 🔒 admin | Update hotel                                                                               |
| DELETE | `/api/v1/admin/hotels/:id`   | 🔒 admin | Delete hotel                                                                               |

### Rooms

| Method | Path                                           | Auth     | Description             |
| ------ | ---------------------------------------------- | -------- | ----------------------- |
| GET    | `/api/v1/rooms?hotel_id=&check_in=&check_out=` | —        | **Availability search** |
| GET    | `/api/v1/rooms/:id`                            | —        | Room detail             |
| POST   | `/api/v1/admin/hotels/:id/rooms`               | 🔒 admin | Create room             |
| PUT    | `/api/v1/admin/rooms/:id`                      | 🔒 admin | Update room             |
| DELETE | `/api/v1/admin/rooms/:id`                      | 🔒 admin | Delete room             |

### Bookings

| Method | Path                                | Auth     | Description              |
| ------ | ----------------------------------- | -------- | ------------------------ |
| POST   | `/api/v1/bookings`                  | ✅       | Create booking           |
| GET    | `/api/v1/bookings`                  | ✅       | My bookings              |
| GET    | `/api/v1/bookings/:id`              | ✅       | Booking detail           |
| PATCH  | `/api/v1/bookings/:id/cancel`       | ✅       | Cancel booking           |
| GET    | `/api/v1/admin/bookings`            | 🔒 admin | All bookings (paginated) |
| PATCH  | `/api/v1/admin/bookings/:id/status` | 🔒 admin | Update status            |

### Payments

| Method | Path                              | Auth | Description              |
| ------ | --------------------------------- | ---- | ------------------------ |
| POST   | `/api/v1/payments/:bookingId/pay` | ✅   | Pay for a booking (mock) |
| GET    | `/api/v1/payments/:bookingId`     | ✅   | Payment detail           |

### Reviews

| Method | Path                         | Auth | Description                |
| ------ | ---------------------------- | ---- | -------------------------- |
| POST   | `/api/v1/reviews`            | ✅   | Create review (after stay) |
| GET    | `/api/v1/hotels/:id/reviews` | —    | List hotel reviews         |

### Admin

| Method | Path                  | Auth     | Description |
| ------ | --------------------- | -------- | ----------- |
| GET    | `/api/v1/admin/stats` | 🔒 admin | Basic stats |

## Example Flow

```bash
# 1. Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane Doe","email":"jane@example.com","password":"secret123"}'

# 2. Save token
TOKEN="<token from response>"

# 3. Search hotels
curl "http://localhost:8080/api/v1/hotels?city=New York"

# 4. Search available rooms
curl "http://localhost:8080/api/v1/rooms?hotel_id=<hotel_id>&check_in=2026-01-10&check_out=2026-01-12"

# 5. Create booking
curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"room_id":"<room_id>","check_in":"2026-01-10","check_out":"2026-01-12","guests":2}'

# 6. Pay
curl -X POST http://localhost:8080/api/v1/payments/<booking_id>/pay \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"method":"card"}'
```

## Switching to PostgreSQL

```env
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=hotel_booking
```

Then `go run cmd/server/main.go` — GORM auto-migrates on startup.

## Project Architecture

```
handler → service → repository → models
```

- **Handlers** — HTTP concerns (bind, validate, respond)
- **Services** — Business logic (booking conflicts, payment, reviews)
- **Repositories** — Data access (GORM queries)
- **Models** — GORM entities with UUID primary keys

## Production Checklist

- [ ] Set a strong `JWT_SECRET`
- [ ] Use PostgreSQL (`DB_DRIVER=postgres`)
- [ ] Replace mock payment with real gateway (Stripe / SSLCommerz)
- [ ] Add rate limiting (`echo/middleware.RateLimiter`)
- [ ] Add request logging / tracing (OpenTelemetry)
- [ ] Add database transactions for booking + payment
- [ ] Configure CORS origins for your frontend domain
- [ ] Use a reverse proxy (Nginx / Caddy) with TLS

## License

MIT
