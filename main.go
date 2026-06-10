package main

import (
	"fmt"
	"log"
	"net/http"

	"hotel-api/config"
	_ "hotel-api/docs"
	"hotel-api/internal/db"
	"hotel-api/internal/handler"
	"hotel-api/internal/middleware"
	"hotel-api/internal/repository"
	"hotel-api/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Hotel Booking API
// @version 1.0
// @description A REST API for hotel bookings with room availability, guest management, and booking lifecycle.
// @host localhost:8080
// @BasePath /v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	log.Println("[hotel-api] Loading config...")
	cfg := config.Load()

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	log.Printf("[hotel-api] Opening database: %s\n", cfg.Database.Path)
	database := db.Open(cfg.Database.Path)
	defer database.Close()

	if cfg.Database.SeedOnEmpty {
		db.AutoMigrate(database, cfg.Database.SeedDir)
	}

	hotelRepo := repository.NewHotelRepository(database)
	roomRepo := repository.NewRoomRepository(database)
	guestRepo := repository.NewGuestRepository(database)
	bookingRepo := repository.NewBookingRepository(database)

	hotelSvc := service.NewHotelService(hotelRepo)
	roomSvc := service.NewRoomService(roomRepo)
	guestSvc := service.NewGuestService(guestRepo, bookingRepo)
	bookingSvc := service.NewBookingService(bookingRepo, roomRepo, database)

	hotelHandler := handler.NewHotelHandler(hotelSvc, roomSvc)
	roomHandler := handler.NewRoomHandler(roomSvc)
	guestHandler := handler.NewGuestHandler(guestSvc)
	bookingHandler := handler.NewBookingHandler(bookingSvc)

	r := gin.Default()
	r.Use(middleware.RequestID())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	if cfg.Swagger.Enabled {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		r.GET("/openapi.json", func(c *gin.Context) {
			c.File("./docs/swagger.json")
		})
	}

	v1 := r.Group(cfg.Server.BasePath)
	v1.Use(middleware.APIKeyAuth(cfg))
	{
		v1.GET("/hotels", hotelHandler.ListHotels)
		v1.GET("/hotels/:id", hotelHandler.GetHotel)
		v1.GET("/hotels/:id/rooms", hotelHandler.GetHotelRooms)
		v1.GET("/hotels/:id/availability", hotelHandler.GetHotelAvailability)

		v1.GET("/rooms/:id", roomHandler.GetRoom)

		v1.POST("/bookings", bookingHandler.CreateBooking)
		v1.GET("/bookings/:id", bookingHandler.GetBooking)
		v1.GET("/bookings/confirm/:no", bookingHandler.GetBookingByConfirmation)
		v1.DELETE("/bookings/:id", bookingHandler.CancelBooking)

		v1.POST("/guests", guestHandler.CreateGuest)
		v1.GET("/guests/:id", guestHandler.GetGuest)
		v1.GET("/guests/:id/bookings", guestHandler.GetGuestBookings)
	}

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("[hotel-api] Swagger UI: http://localhost:%d/swagger/index.html\n", cfg.Server.Port)
	log.Printf("[hotel-api] Server listening on %s\n", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("[hotel-api] Server failed: %v", err)
	}
}
