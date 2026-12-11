package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"eventbooking/internal/model"
	"eventbooking/internal/service"
)

// AttendeeHandler speaks HTTP only: bind, call the service, return JSON.
type AttendeeHandler struct {
	svc service.AttendeeService
}

func NewAttendeeHandler(svc service.AttendeeService) *AttendeeHandler {
	return &AttendeeHandler{svc: svc}
}

// Register attaches the attendee routes to an /api/v1 group.
func (h *AttendeeHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/attendees")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.GET("/:id/bookings", h.Bookings)
}

func (h *AttendeeHandler) Create(c *gin.Context) {
	var in model.AttendeeInput
	if !bindJSON(c, &in) {
		return
	}
	a, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/v1/attendees/%d", a.ID))
	c.JSON(http.StatusCreated, a)
}

func (h *AttendeeHandler) List(c *gin.Context) {
	p, err := parsePagination(c)
	if err != nil {
		writeError(c, err)
		return
	}
	res, err := h.svc.List(c.Request.Context(), p, c.Query("search"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AttendeeHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	a, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AttendeeHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	var in model.AttendeeInput
	if !bindJSON(c, &in) {
		return
	}
	a, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AttendeeHandler) Bookings(c *gin.Context) {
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
	res, err := h.svc.Bookings(c.Request.Context(), id, p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
