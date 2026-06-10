package handler

import (
	"errors"
	"net/http"

	"hotel-api/internal/model"
	"hotel-api/internal/service"

	"github.com/gin-gonic/gin"
)

type RoomHandler struct {
	svc *service.RoomService
}

func NewRoomHandler(svc *service.RoomService) *RoomHandler {
	return &RoomHandler{svc: svc}
}

// GetRoom godoc
// @Summary Get room by ID
// @Description Get detailed information about a specific room
// @Tags rooms
// @Security ApiKeyAuth
// @Param id path string true "Room ID"
// @Produce json
// @Success 200 {object} model.RoomResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/rooms/{id} [get]
func (h *RoomHandler) GetRoom(c *gin.Context) {
	id := c.Param("id")

	room, err := h.svc.GetRoom(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := room.ToResponse()
	c.JSON(http.StatusOK, resp)
}

// GetRoomAvailability godoc
// @Summary Get room availability
// @Description Get availability for a specific room for a date range
// @Tags rooms
// @Security ApiKeyAuth
// @Param id path string true "Room ID"
// @Param check_in query string true "Check-in date (YYYY-MM-DD)"
// @Param check_out query string true "Check-out date (YYYY-MM-DD)"
// @Produce json
// @Success 200 {array} model.AvailabilityResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/rooms/{id}/availability [get]
func (h *RoomHandler) GetRoomAvailability(c *gin.Context) {
	roomID := c.Param("id")
	checkIn := c.Query("check_in")
	checkOut := c.Query("check_out")

	if checkIn == "" || checkOut == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "check_in and check_out query params are required"})
		return
	}

	avail, err := h.svc.GetRoomAvailability(c.Request.Context(), roomID, checkIn, checkOut)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]model.AvailabilityResponse, len(avail))
	for i, a := range avail {
		responses[i] = a.ToResponse()
	}
	c.JSON(http.StatusOK, responses)
}
