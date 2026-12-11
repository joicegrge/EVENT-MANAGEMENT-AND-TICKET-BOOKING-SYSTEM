package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"eventbooking/internal/model"
	"eventbooking/internal/service"
)

// VenueHandler speaks HTTP only: bind, call the service, return JSON.
type VenueHandler struct {
	svc service.VenueService
}

func NewVenueHandler(svc service.VenueService) *VenueHandler {
	return &VenueHandler{svc: svc}
}

// Register attaches the venue routes to an /api/v1 group.
func (h *VenueHandler) Register(rg *gin.RouterGroup) {
	g := rg.Group("/venues")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

func (h *VenueHandler) Create(c *gin.Context) {
	var in model.VenueInput
	if !bindJSON(c, &in) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/v1/venues/%d", v.ID))
	c.JSON(http.StatusCreated, v)
}

func (h *VenueHandler) List(c *gin.Context) {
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

func (h *VenueHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	v, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *VenueHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	var in model.VenueInput
	if !bindJSON(c, &in) {
		return
	}
	v, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *VenueHandler) Delete(c *gin.Context) {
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
