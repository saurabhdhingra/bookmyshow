# BookMyShow - Movie Reservation System

A comprehensive movie reservation system backend built with Go that allows users to browse movies, view showtimes, reserve seats, and manage their reservations.

## Features

- **User Authentication & Authorization**

  - User registration and login
  - Role-based access control (admin and regular users)
  - JWT authentication

- **Movie Management**

  - Browse movies with filtering by genre
  - Detailed movie information
  - Admin can add, update, and delete movies

- **Theater Management**

  - Multiple theaters with screens and seats
  - Admin can manage theaters, screens, and seats

- **Showtime Management**

  - Schedule movie showtimes for specific screens
  - Time conflict prevention

- **Reservation System**

  - Seat selection with real-time availability
  - Seat reservation with conflict prevention
  - Reservation management (view, cancel)

- **Admin Features**
  - User management
  - Reporting on reservations and revenue
  - Complete system management

## Tech Stack

- **Language**: Go
- **Framework**: Gin Web Framework
- **ORM**: GORM
- **Database**: PostgreSQL
- **Authentication**: JWT

## Project Structure

```
├── cmd
│   └── api
│       └── main.go          # Application entry point
├── config
│   └── config.go            # Configuration manager
├── database
│   ├── connection.go        # Database connection setup
│   └── migrations           # Database migrations
├── handlers                 # HTTP request handlers
├── middleware               # HTTP middleware
├── models                   # Data models
├── repository               # Data access layer
├── router                   # Route definitions
├── services                 # Business logic
└── .env                     # Environment variables
```

## Setup and Installation

### Prerequisites

- Go 1.21 or higher
- PostgreSQL

### Installation Steps

1. Clone the repository:

   ```
   git clone https://github.com/yourusername/bookmyshow.git
   cd bookmyshow
   ```

2. Install dependencies:

   ```
   go mod download
   ```

3. Set up environment variables:

   - Copy `.env.example` to `.env`
   - Update the values in `.env` for your environment

4. Set up the database:

   ```
   createdb bookmyshow
   ```

5. Run the application:

   ```
   go run cmd/api/main.go
   ```

6. The API will be available at `http://localhost:8080`

## API Endpoints

### Authentication

- `POST /api/auth/register` - Register a new user
- `POST /api/auth/login` - Login and get JWT token

### User Profile

- `GET /api/user/profile` - Get user profile
- `PUT /api/user/profile` - Update user profile
- `PUT /api/user/password` - Change password

### Movies

- `GET /api/movies` - List all movies
- `GET /api/movies/:id` - Get movie details
- `GET /api/genres` - List all genres

### Theaters

- `GET /api/theaters` - List all theaters
- `GET /api/theaters/:id` - Get theater details
- `GET /api/theaters/:id/screens` - List screens in a theater
- `GET /api/theaters/screens/:id` - Get screen details
- `GET /api/theaters/screens/:id/seats` - List seats in a screen

### Showtimes

- `GET /api/showtimes` - List all showtimes
- `GET /api/showtimes/:id` - Get showtime details
- `GET /api/showtimes/:id/seats` - Get available seats for a showtime

### Reservations

- `POST /api/reservations` - Create a new reservation
- `GET /api/reservations` - List user's reservations
- `GET /api/reservations/:id` - Get reservation details
- `PUT /api/reservations/:id/cancel` - Cancel a reservation

### Admin Endpoints

- `POST /api/admin/movies` - Create a new movie
- `PUT /api/admin/movies/:id` - Update a movie
- `DELETE /api/admin/movies/:id` - Delete a movie
- `POST /api/admin/genres` - Create a new genre
- `POST /api/admin/theaters` - Create a new theater
- `PUT /api/admin/theaters/:id` - Update a theater
- `DELETE /api/admin/theaters/:id` - Delete a theater
- `POST /api/admin/screens` - Create a new screen
- `PUT /api/admin/screens/:id` - Update a screen
- `DELETE /api/admin/screens/:id` - Delete a screen
- `POST /api/admin/seats` - Create a new seat
- `POST /api/admin/screens/:id/seats/batch` - Create multiple seats
- `DELETE /api/admin/seats/:id` - Delete a seat
- `POST /api/admin/showtimes` - Create a new showtime
- `PUT /api/admin/showtimes/:id` - Update a showtime
- `DELETE /api/admin/showtimes/:id` - Delete a showtime
- `GET /api/admin/users` - List all users
- `PUT /api/admin/users/:id/promote` - Promote a user to admin
- `GET /api/admin/reservations` - List all reservations
- `GET /api/admin/reports/revenue` - Get revenue reports

## Default Admin Credentials

- Email: admin@example.com
- Password: admin123

## License

This project is licensed under the MIT License - see the LICENSE file for details.
