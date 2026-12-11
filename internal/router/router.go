package router

import (
	"github.com/gin-gonic/gin"

	"eventbooking/internal/handler"
)

// Handlers collects every module's handler.
type Handlers struct {
	Venue    *handler.VenueHandler
	Attendee *handler.AttendeeHandler
	Event    *handler.EventHandler
	Booking  *handler.BookingHandler
	Report   *handler.ReportHandler
}

// New builds the Gin engine with all /api/v1 routes registered.
func New(h Handlers) *gin.Engine {
	r := gin.Default()
	r.HandleMethodNotAllowed = true
	r.NoRoute(handler.NoRoute)
	r.NoMethod(handler.NoMethod)

	v1 := r.Group("/api/v1")
	h.Venue.Register(v1)
	h.Attendee.Register(v1)
	h.Event.Register(v1)
	h.Booking.Register(v1)
	h.Report.Register(v1)

	return r
}
