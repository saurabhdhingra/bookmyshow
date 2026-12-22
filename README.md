# 🎬 BookMyShow — Movie Reservation System

A full-stack movie reservation system: browse what's showing, pick your seats on an
interactive seat map, and manage your bookings. Built with a **Go (Gin + GORM)** REST
API, a **React (Vite)** frontend with a minimalist cinematic UI, and a **PostgreSQL**
database — all wired together with **Docker Compose** so the whole thing runs with a
single command.

<p align="center">
  <img src="docs/screenshots/03-movies-browse.png" alt="Browse movies" width="80%" />
</p>

---

## ✨ Features

- **Authentication** — register / login with JWT, role-based access (user vs admin).
- **Browse & discover** — movie grid with genre filtering and instant client-side search.
- **Showtimes** — per-movie showtimes grouped by theater, across the next few days.
- **Interactive seat map** — real-time seat availability, multi-seat selection, live price summary.
- **Bookings** — view your reservations and cancel upcoming ones.
- **Admin API** — movie/theater/screen/seat/showtime management, plus dashboard stats and
  revenue / popular-movie / popular-theater reporting.
- **Seeded demo data** — 8 movies, 2 theaters, seat maps and showtimes are created on first
  boot so the app is usable immediately.

### UI gallery

| Login | Movie detail |
|---|---|
| ![Login](docs/screenshots/01-login.png) | ![Movie detail](docs/screenshots/05-movie-detail.png) |

| Seat selection | My bookings |
|---|---|
| ![Seat selection](docs/screenshots/06-seat-selection.png) | ![My bookings](docs/screenshots/07-my-bookings.png) |

---

## 🏗 Architecture

```
┌──────────────┐      HTTP/JSON       ┌──────────────┐      SQL      ┌──────────────┐
│   Frontend   │  ───────────────▶    │   Go API     │  ─────────▶   │ PostgreSQL   │
│ React + Vite │   (JWT in header)    │  Gin + GORM  │               │              │
│  nginx:80    │  ◀───────────────    │   :8080      │  ◀─────────   │   :5432      │
└──────────────┘                      └──────────────┘               └──────────────┘
   container                             container                      container
```

- In Docker, **nginx serves the React bundle and reverse-proxies `/api` to the backend**,
  so the browser talks to a single origin (no CORS needed).
- In local dev, the Vite dev server (`:5173`) calls the Go API (`:8080`) directly, and the
  API's CORS middleware allows the dev origin.

### Backend layering

```
cmd/api        → entry point (loads env, connects DB, starts server)
router         → route definitions + middleware wiring
middleware     → JWT auth, admin guard, CORS, DB injection
handlers       → HTTP layer: parse request, call service, write JSON
services       → business logic (auth, movies, theaters, showtimes, reservations, analytics)
models         → GORM models + request/response DTOs
database       → connection, auto-migration, seed (admin + demo catalogue)
```

The frontend mirrors this separation: `api/` (axios client + interceptors),
`context/` (auth + toast), `components/` (reusable UI), `pages/` (routed screens).

---

## 🚀 Quick start (Docker — recommended)

**Prerequisites:** Docker + Docker Compose.

```bash
docker compose up --build
```

Then open **http://localhost:3000**.

| Service  | URL                     |
|----------|-------------------------|
| Frontend | http://localhost:3000   |
| API      | http://localhost:8080   |
| Postgres | localhost:5432 (internal) |

**Demo credentials**

| Role  | Email               | Password  |
|-------|---------------------|-----------|
| Admin | admin@example.com   | admin123  |

Or just click **Create an account** and book as a new user.

To stop and wipe the database (so the demo data re-seeds fresh):

```bash
docker compose down -v
```

---

## 🧑‍💻 Running locally (without Docker)

**Backend** (needs Go ≥ 1.25 and a running PostgreSQL):

```bash
cp .env.example .env          # adjust DB credentials as needed
createdb bookmyshow
go mod download
go run ./cmd/api              # API on http://localhost:8080
```

**Frontend** (needs Node ≥ 20):

```bash
cd frontend
npm install
npm run dev                   # Vite dev server on http://localhost:5173
```

The frontend reads the API base URL from `VITE_API_URL` (defaults to
`http://localhost:8080/api`).

---

## 📡 API reference

All data routes require `Authorization: Bearer <token>`. Public routes: register & login.

### Auth
| Method | Path                  | Description              |
|--------|-----------------------|--------------------------|
| POST   | `/api/auth/register`  | Register a new user      |
| POST   | `/api/auth/login`     | Login, returns JWT + user|

### User
| Method | Path                  | Description         |
|--------|-----------------------|---------------------|
| GET    | `/api/user/profile`   | Get profile         |
| PUT    | `/api/user/profile`   | Update name         |
| PUT    | `/api/user/password`  | Change password     |

### Movies & genres
| Method | Path                | Description        |
|--------|---------------------|--------------------|
| GET    | `/api/movies`       | List movies        |
| GET    | `/api/movies/:id`   | Movie details      |
| GET    | `/api/genres`       | List genres        |

### Theaters, showtimes, reservations
| Method | Path                             | Description                 |
|--------|----------------------------------|-----------------------------|
| GET    | `/api/theaters`                  | List theaters               |
| GET    | `/api/showtimes`                 | List showtimes              |
| GET    | `/api/showtimes/:id`             | Showtime details            |
| GET    | `/api/showtimes/:id/seats`       | Seats + availability status |
| POST   | `/api/reservations`              | Create a reservation        |
| GET    | `/api/reservations`              | List my reservations        |
| PUT    | `/api/reservations/:id/cancel`   | Cancel a reservation        |

### Admin (requires admin role)
Movie / genre / theater / screen / seat / showtime CRUD, plus:
`GET /api/admin/dashboard`, `GET /api/admin/reports/revenue`,
`GET /api/admin/reports/popular-movies`, `GET /api/admin/reports/popular-theaters`,
`GET /api/admin/users`, `PUT /api/admin/users/:id/promote`.

**Example — book two seats:**
```bash
curl -X POST http://localhost:8080/api/reservations \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"showtime_id": 1, "seat_ids": [1, 2]}'
```

---

## 🐳 Dockerization

This project is a hands-on tour of containerizing a multi-service app. A dedicated,
beginner-friendly walkthrough lives in **[docs/DOCKERIZATION.md](docs/DOCKERIZATION.md)** —
it explains multi-stage builds, why the images are tiny, the compose networking model,
healthchecks, and volumes.

TL;DR of what's here:
- **`Dockerfile`** — multi-stage Go build → a ~15 MB static binary on `alpine`, run as a non-root user.
- **`frontend/Dockerfile`** — multi-stage Node build → static bundle served by `nginx`.
- **`frontend/nginx.conf`** — SPA fallback + `/api` reverse proxy to the backend.
- **`docker-compose.yml`** — Postgres (with healthcheck + named volume) → backend → frontend.

---

## 🧰 Tech stack

| Layer     | Tech                                             |
|-----------|--------------------------------------------------|
| Frontend  | React 19, Vite, React Router, Framer Motion, Axios |
| Backend   | Go, Gin, GORM, JWT, bcrypt                        |
| Database  | PostgreSQL 16                                     |
| Infra     | Docker, Docker Compose, nginx                     |

---

## 📁 Project structure

```
bookmyshow/
├── cmd/api/              # main.go — entry point
├── config/              # env-driven config
├── database/            # connection, migrations, seed (admin + demo catalogue)
├── handlers/            # HTTP handlers
├── middleware/          # auth, admin guard, CORS, DB injection
├── models/             # GORM models + DTOs
├── router/             # routes
├── services/           # business logic + admin analytics
├── frontend/           # React + Vite app
│   ├── src/api/        # axios client
│   ├── src/context/    # auth + toast providers
│   ├── src/components/ # Navbar, MovieCard, SeatMap, ...
│   ├── src/pages/      # Login, Register, Movies, MovieDetail, Booking, MyBookings
│   ├── Dockerfile
│   └── nginx.conf
├── Dockerfile
├── docker-compose.yml
└── docs/               # DOCKERIZATION.md + screenshots
```

---

## 🎤 What to explain in an interview

> A concise crib sheet for talking about this project with confidence.

**1. "Walk me through the architecture."**
Three containers — a React/nginx frontend, a Go (Gin) REST API, and PostgreSQL —
orchestrated by Docker Compose. nginx serves the static bundle and reverse-proxies `/api`
to the backend, so the browser hits one origin. The backend is layered: handlers (HTTP) →
services (business logic) → models/GORM (persistence), with middleware for JWT auth, an
admin guard, CORS, and DB injection.

**2. "How does authentication work?"**
On login the server verifies the bcrypt password hash and issues a JWT containing the user
id, email, and role. The frontend stores it in `localStorage` and an axios request
interceptor attaches it as a `Bearer` token. A response interceptor catches `401`s, clears
the token, and redirects to login. Protected routes are guarded both server-side
(middleware) and client-side (a `ProtectedRoute` wrapper).

**3. "How do you prevent double-booking a seat?"**
Reservation creation runs inside a **database transaction**. Before inserting, it checks
that none of the requested seats already have a *confirmed* reservation for that showtime
(a join across `reserved_seats` + `reservations`). If any seat is taken, the whole
transaction rolls back. Seats are stored as `reserved_seat` join rows, so availability is
derived by diffing the screen's seats against confirmed reservations.

**4. "Why Go + Gin + GORM?"**
Go gives a small, fast, statically-compiled binary (great for containers — the runtime
image is ~15 MB). Gin is a lightweight HTTP router with good middleware ergonomics; GORM
handles migrations and relationships (movies↔genres many-to-many, theater→screens→seats,
showtime→reservations→reserved_seats) without hand-writing SQL.

**5. "Tell me about the Dockerization."**
Both images use **multi-stage builds**: a heavy build stage (full Go/Node toolchain) and a
tiny runtime stage (static binary on alpine; static bundle on nginx). Compose wires them
on a private network where services resolve each other by name (`db`, `backend`). Postgres
has a **healthcheck**, and the backend `depends_on` it being healthy, so startup is
ordered. Data persists in a named volume.

**6. "What would you improve with more time?"**
Seat-level optimistic locking / a short seat-hold TTL for high-concurrency booking;
payment integration; server-side pagination on the movie list; moving the demo seed behind
a flag; a proper migration tool (e.g. golang-migrate) instead of GORM auto-migrate for
production; and an admin dashboard UI on top of the existing analytics endpoints.

**7. "Honest limitations?"**
Auth tokens live in `localStorage` (simple, but vulnerable to XSS — httpOnly cookies would
be stronger). The `change password` flow is implemented in a roundabout way inherited from
the original codebase. There's no payment step — bookings are confirmed immediately.

---

## 📝 Notes & honest disclosures

- The React frontend, CORS middleware, demo-content seed, Docker setup, and this
  documentation were added on top of the original Go backend. Several pre-existing compile
  errors in the backend (an incomplete admin/reporting layer, a wrong seeded password hash,
  a bad logger call) were fixed in the process so the project builds and runs cleanly.
- Movie posters use generated gradient placeholders (no real poster URLs are shipped, to
  avoid broken external links). Dropping real `poster_url` values into the movies will show
  them automatically.

## 🙏 Acknowledgement

Backend project brief: https://roadmap.sh/projects/movie-reservation-system
