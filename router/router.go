package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yourusername/bookmyshow/config"
	"github.com/yourusername/bookmyshow/handlers"
	"github.com/yourusername/bookmyshow/middleware"
	"github.com/yourusername/bookmyshow/services"
	"github.com/yourusername/bookmyshow/repositories"
	"gorm.io/gorm"
)

// SetupRouter sets up all routes for the application
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Add database middleware
	r.Use(middleware.DBMiddleware(db))

	// Create repositories
	userRepo := repositories.NewUserRepository(db)
	movieRepo := repositories.NewMovieRepository(db)
	theaterRepo := repositories.NewTheaterRepository(db)
	showtimeRepo := repositories.NewShowtimeRepository(db)
	reservationRepo := repositories.NewReservationRepository(db)

	// Create services
	authService := services.NewAuthService(db, cfg)
	movieService := services.NewMovieService(db)
	theaterService := services.NewTheaterService(db)
	showtimeService := services.NewShowtimeService(db)
	reservationService := services.NewReservationService(db)
	adminService := services.NewAdminService(userRepo, movieRepo, theaterRepo, showtimeRepo, reservationRepo)

	// Create handlers
	authHandler := handlers.NewAuthHandler(authService)
	movieHandler := handlers.NewMovieHandler(movieService)
	theaterHandler := handlers.NewTheaterHandler(theaterService)
	showtimeHandler := handlers.NewShowtimeHandler(showtimeService)
	reservationHandler := handlers.NewReservationHandler(reservationService)
	adminHandler := handlers.NewAdminHandler(movieService, theaterService, showtimeService, reservationService, authService)

	// API routes
	api := r.Group("/api")
	{
		// Public routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes (require authentication)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// User routes
			user := protected.Group("/user")
			{
				user.GET("/profile", authHandler.GetProfile)
				user.PUT("/profile", authHandler.UpdateProfile)
				user.PUT("/password", authHandler.ChangePassword)
			}

			// Movie routes
			movies := protected.Group("/movies")
			{
				movies.GET("", movieHandler.GetMovies)
				movies.GET("/:id", movieHandler.GetMovie)
			}

			// Genre routes
			genres := protected.Group("/genres")
			{
				genres.GET("", movieHandler.GetGenres)
			}

			// Theater routes
			theaters := protected.Group("/theaters")
			{
				theaters.GET("", theaterHandler.GetTheaters)
				theaters.GET("/:id", theaterHandler.GetTheater)
				theaters.GET("/:id/screens", theaterHandler.GetScreens)
				theaters.GET("/screens/:id", theaterHandler.GetScreen)
				theaters.GET("/screens/:id/seats", theaterHandler.GetSeats)
			}

			// Showtime routes
			showtimes := protected.Group("/showtimes")
			{
				showtimes.GET("", showtimeHandler.GetShowtimes)
				showtimes.GET("/:id", showtimeHandler.GetShowtime)
				showtimes.GET("/:id/seats", reservationHandler.GetAvailableSeats)
			}

			// Reservation routes
			reservations := protected.Group("/reservations")
			{
				reservations.POST("", reservationHandler.CreateReservation)
				reservations.GET("", reservationHandler.GetUserReservations)
				reservations.GET("/:id", reservationHandler.GetReservation)
				reservations.PUT("/:id/cancel", reservationHandler.CancelReservation)
			}

			// Admin routes (require admin role)
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				// Admin dashboard
				admin.GET("/dashboard", adminHandler.GetDashboardStats)
				
				// Admin movie management
				admin.POST("/movies", movieHandler.CreateMovie)
				admin.PUT("/movies/:id", movieHandler.UpdateMovie)
				admin.DELETE("/movies/:id", movieHandler.DeleteMovie)

				// Admin genre management
				admin.POST("/genres", movieHandler.CreateGenre)

				// Admin theater management
				admin.POST("/theaters", theaterHandler.CreateTheater)
				admin.PUT("/theaters/:id", theaterHandler.UpdateTheater)
				admin.DELETE("/theaters/:id", theaterHandler.DeleteTheater)

				// Admin screen management
				admin.POST("/screens", theaterHandler.CreateScreen)
				admin.PUT("/screens/:id", theaterHandler.UpdateScreen)
				admin.DELETE("/screens/:id", theaterHandler.DeleteScreen)

				// Admin seat management
				admin.POST("/seats", theaterHandler.CreateSeat)
				admin.POST("/screens/:id/seats/batch", theaterHandler.CreateSeats)
				admin.DELETE("/seats/:id", theaterHandler.DeleteSeat)

				// Admin showtime management
				admin.POST("/showtimes", showtimeHandler.CreateShowtime)
				admin.PUT("/showtimes/:id", showtimeHandler.UpdateShowtime)
				admin.DELETE("/showtimes/:id", showtimeHandler.DeleteShowtime)

				// Admin reporting
				admin.GET("/reservations", adminHandler.GetAllReservations)
				admin.GET("/reports/revenue", adminHandler.GetRevenueReport)
				admin.GET("/reports/popular-movies", adminHandler.GetPopularMovies)
				admin.GET("/reports/popular-theaters", adminHandler.GetPopularTheaters)
			}
		}
	}

	return r
} 