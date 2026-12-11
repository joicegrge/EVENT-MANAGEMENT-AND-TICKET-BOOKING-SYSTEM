package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"eventbooking/internal/service"
)

// ReportHandler exposes the required queries from the brief. Read-only.
type ReportHandler struct {
	svc service.ReportService
}

func NewReportHandler(svc service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

// Register attaches the report routes to an /api/v1 group.
func (h *ReportHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/events/upcoming", h.Upcoming)
	rg.GET("/events/available", h.Available)
	rg.GET("/events/full", h.Full)
	rg.GET("/events/ticket-summary", h.TicketSummary)
	rg.GET("/attendees/max-bookers", h.MaxBookers)
}

func (h *ReportHandler) Upcoming(c *gin.Context) {
	p, err := parsePagination(c)
	if err != nil {
		writeError(c, err)
		return
	}
	res, err := h.svc.UpcomingEvents(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *ReportHandler) Available(c *gin.Context) {
	p, err := parsePagination(c)
	if err != nil {
		writeError(c, err)
		return
	}
	res, err := h.svc.EventsWithAvailableTickets(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *ReportHandler) Full(c *gin.Context) {
	p, err := parsePagination(c)
	if err != nil {
		writeError(c, err)
		return
	}
	res, err := h.svc.FullEvents(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *ReportHandler) TicketSummary(c *gin.Context) {
	rows, err := h.svc.TicketSummary(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": len(rows)})
}

func (h *ReportHandler) MaxBookers(c *gin.Context) {
	rows, err := h.svc.AttendeesWithMostTickets(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": len(rows)})
}
