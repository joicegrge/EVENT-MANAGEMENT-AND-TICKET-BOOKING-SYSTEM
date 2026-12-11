package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"eventbooking/internal/model"
	"eventbooking/internal/service"
)

// BookingHandler speaks HTTP only: bind, call the service, return JSON.
type BookingHandler struct {
	svc service.BookingService
}

func NewBookingHandler(svc service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

// Register attaches booking routes. The event-bookings route lives under /events.
func (h *BookingHandler) Register(rg *gin.RouterGroup) {
	b := rg.Group("/bookings")
	b.POST("", h.Book)
	b.GET("/:id", h.Get)
	b.POST("/:id/cancel", h.Cancel)

	rg.GET("/events/:id/bookings", h.ForEvent)
}

func (h *BookingHandler) Book(c *gin.Context) {
	var in model.BookingInput
	if !bindJSON(c, &in) {
		return
	}
	bk, err := h.svc.Book(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/v1/bookings/%d", bk.ID))
	c.JSON(http.StatusCreated, bk)
}

func (h *BookingHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	bk, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, bk)
}

func (h *BookingHandler) Cancel(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	bk, err := h.svc.Cancel(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, bk)
}

func (h *BookingHandler) ForEvent(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	p, err := parsePagination(c)
	if err != nil {
		writeError(c, err)
		return
	}
	res, err := h.svc.ForEvent(c.Request.Context(), id, p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
