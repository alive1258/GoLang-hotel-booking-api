package main

import (
	"log"

	"hotel-booking-api/internal/config"
	"hotel-booking-api/internal/database"
	"hotel-booking-api/internal/handler"
	"hotel-booking-api/internal/middleware"
	"hotel-booking-api/internal/repository"
	"hotel-booking-api/internal/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)
	database.Migrate(db)
	database.Seed(db)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	hotelRepo := repository.NewHotelRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	reviewRepo := repository.NewReviewRepository(db)

	// Services
	authSvc := service.NewAuthService(userRepo, cfg)
	hotelSvc := service.NewHotelService(hotelRepo, roomRepo)
	roomSvc := service.NewRoomService(roomRepo, hotelRepo)
	bookingSvc := service.NewBookingService(bookingRepo, roomRepo, hotelRepo, paymentRepo)
	paymentSvc := service.NewPaymentService(paymentRepo, bookingRepo)
	reviewSvc := service.NewReviewService(reviewRepo, bookingRepo, hotelRepo)

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	hotelH := handler.NewHotelHandler(hotelSvc)
	roomH := handler.NewRoomHandler(roomSvc)
	bookingH := handler.NewBookingHandler(bookingSvc)
	paymentH := handler.NewPaymentHandler(paymentSvc)
	reviewH := handler.NewReviewHandler(reviewSvc)
	adminH := handler.NewAdminHandler(hotelSvc, roomSvc, bookingSvc, userRepo)

	e := echo.New()
	e.HideBanner = true
	e.Validator = handler.NewValidator()

	// Global middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: cfg.CORSAllowedOrigins,
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.PATCH, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	// Auth middleware
	authMW := middleware.JWTAuth(cfg.JWTSecret)
	adminMW := middleware.AdminOnly()

	// Health
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	api := e.Group("/api/v1")

	// ---- Auth ----
	auth := api.Group("/auth")
	auth.POST("/register", authH.Register)
	auth.POST("/login", authH.Login)
	auth.GET("/me", authH.Me, authMW)

	// ---- Hotels (public read) ----
	hotels := api.Group("/hotels")
	hotels.GET("", hotelH.List)
	hotels.GET("/:id", hotelH.Get)
	hotels.GET("/:id/rooms", roomH.ListByHotel)
	hotels.GET("/:id/reviews", reviewH.ListByHotel)

	// ---- Rooms (public read) ----
	rooms := api.Group("/rooms")
	rooms.GET("", roomH.Search) // availability search
	rooms.GET("/:id", roomH.Get)

	// ---- Bookings (auth required) ----
	bookings := api.Group("/bookings", authMW)
	bookings.POST("", bookingH.Create)
	bookings.GET("", bookingH.ListMine)
	bookings.GET("/:id", bookingH.Get)
	bookings.PATCH("/:id/cancel", bookingH.Cancel)

	// ---- Payments (auth required) ----
	payments := api.Group("/payments", authMW)
	payments.POST("/:bookingId/pay", paymentH.Pay)
	payments.GET("/:bookingId", paymentH.GetByBooking)

	// ---- Reviews (auth required to create) ----
	reviews := api.Group("/reviews")
	reviews.POST("", reviewH.Create, authMW)

	// ---- Admin ----
	admin := api.Group("/admin", authMW, adminMW)
	admin.POST("/hotels", hotelH.Create)
	admin.PUT("/hotels/:id", hotelH.Update)
	admin.DELETE("/hotels/:id", hotelH.Delete)
	admin.POST("/hotels/:id/rooms", roomH.Create)
	admin.PUT("/rooms/:id", roomH.Update)
	admin.DELETE("/rooms/:id", roomH.Delete)
	admin.GET("/bookings", bookingH.ListAll)
	admin.PATCH("/bookings/:id/status", bookingH.UpdateStatus)
	admin.GET("/stats", adminH.Stats)

	log.Printf("🚀 Server running on :%s", cfg.AppPort)
	if err := e.Start(":" + cfg.AppPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}