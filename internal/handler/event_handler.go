package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"eventbooking/internal/model"
	"eventbooking/internal/service"
)

// EventHandler speaks HTTP only: bind, call the service, return JSON.
type EventHandler struct {
	svc service.EventService
}

func NewEventHandler(svc service.EventService) *EventHandler {
	return &EventHandler{svc: svc}
}

// Register attaches the event routes to an /api/v1 group.
func (h *EventHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/events")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

func (h *EventHandler) Create(c *gin.Context) {
	var in model.EventInput
	if !bindJSON(c, &in) {
		return
	}
	e, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/v1/events/%d", e.ID))
	c.JSON(http.StatusCreated, e)
}

// List supports ?search=&date=&date_from=&date_to=&status=&venue_id=&page=&limit=
func (h *EventHandler) List(c *gin.Context) {
	p, err := parsePagination(c)
	if err != nil {
		writeError(c, err)
		return
	}
	venueID, err := parseOptionalInt(c, "venue_id")
	if err != nil {
		writeError(c, err)
		return
	}
	f := model.EventFilter{
		Search:   c.Query("search"),
		Date:     c.Query("date"),
		DateFrom: c.Query("date_from"),
		DateTo:   c.Query("date_to"),
		Status:   c.Query("status"),
		VenueID:  venueID,
	}
	if f.Status != "" && !validEventStatus(f.Status) {
		writeError(c, validationErr("status must be one of: upcoming, ongoing, completed, cancelled"))
		return
	}
	res, err := h.svc.List(c.Request.Context(), p, f)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *EventHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	e, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *EventHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	var in model.EventInput
	if !bindJSON(c, &in) {
		return
	}
	e, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *EventHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
