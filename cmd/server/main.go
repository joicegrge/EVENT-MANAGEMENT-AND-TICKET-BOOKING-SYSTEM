package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"eventbooking/internal/config"
	"eventbooking/internal/database"
	"eventbooking/internal/handler"
	"eventbooking/internal/repository"
	"eventbooking/internal/router"
	"eventbooking/internal/service"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	// Connects, then auto-migrates the tables from ent/schema.
	client, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("database setup failed: %v", err)
	}
	defer client.Close()
	log.Println("connected to PostgreSQL and migration complete")

	// Repositories (only layer that touches Ent).
	venueRepo := repository.NewVenueRepository(client)
	attendeeRepo := repository.NewAttendeeRepository(client)
	eventRepo := repository.NewEventRepository(client)
	bookingRepo := repository.NewBookingRepository(client)
	reportRepo := repository.NewReportRepository(client)

	// Services (business rules, depend on repository interfaces only).
	venueSvc := service.NewVenueService(venueRepo)
	attendeeSvc := service.NewAttendeeService(attendeeRepo)
	eventSvc := service.NewEventService(eventRepo, venueRepo)
	bookingSvc := service.NewBookingService(bookingRepo, attendeeRepo, eventRepo)
	reportSvc := service.NewReportService(reportRepo)

	// Handlers (HTTP only).
	r := router.New(router.Handlers{
		Venue:    handler.NewVenueHandler(venueSvc),
		Attendee: handler.NewAttendeeHandler(attendeeSvc),
		Event:    handler.NewEventHandler(eventSvc),
		Booking:  handler.NewBookingHandler(bookingSvc),
		Report:   handler.NewReportHandler(reportSvc),
	})

	r.GET("/health", func(c *gin.Context) {
		dbStatus := "up"
		if _, err := client.Venue.Query().Count(c.Request.Context()); err != nil {
			dbStatus = "down"
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": dbStatus})
	})

	log.Printf("server listening on :%s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal(err)
	}
}
