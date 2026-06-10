package handler

import (
	"errors"
	"net/http"
	"strconv"

	"hotel-api/internal/model"
	"hotel-api/internal/service"

	"github.com/gin-gonic/gin"
)

type HotelHandler struct {
	svc     *service.HotelService
	roomSvc *service.RoomService
}

func NewHotelHandler(svc *service.HotelService, roomSvc *service.RoomService) *HotelHandler {
	return &HotelHandler{svc: svc, roomSvc: roomSvc}
}

// ListHotels godoc
// @Summary List all hotels
// @Description Get a list of hotels with optional filters
// @Tags hotels
// @Security ApiKeyAuth
// @Param city query string false "Filter by city"
// @Param country query string false "Filter by country"
// @Param star_rating query int false "Filter by star rating (1-5)"
// @Produce json
// @Success 200 {array} model.HotelResponse
// @Failure 401 {object} map[string]string
// @Router /v1/hotels [get]
func (h *HotelHandler) ListHotels(c *gin.Context) {
	city := c.Query("city")
	country := c.Query("country")
	starRating, _ := strconv.Atoi(c.Query("star_rating"))

	hotels, err := h.svc.ListHotels(c.Request.Context(), city, country, starRating)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]model.HotelResponse, len(hotels))
	for i, hotel := range hotels {
		responses[i] = hotel.ToResponse()
	}
	c.JSON(http.StatusOK, responses)
}

// GetHotel godoc
// @Summary Get hotel by ID
// @Description Get detailed information about a specific hotel
// @Tags hotels
// @Security ApiKeyAuth
// @Param id path string true "Hotel ID"
// @Produce json
// @Success 200 {object} model.HotelResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/hotels/{id} [get]
func (h *HotelHandler) GetHotel(c *gin.Context) {
	id := c.Param("id")

	hotel, err := h.svc.GetHotel(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hotel not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, hotel.ToResponse())
}

// GetHotelRooms godoc
// @Summary List rooms for a hotel
// @Description Get all active rooms for a specific hotel
// @Tags hotels
// @Security ApiKeyAuth
// @Param id path string true "Hotel ID"
// @Produce json
// @Success 200 {array} model.RoomResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/hotels/{id}/rooms [get]
func (h *HotelHandler) GetHotelRooms(c *gin.Context) {
	hotelID := c.Param("id")

	rooms, err := h.svc.GetHotelRooms(c.Request.Context(), hotelID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hotel not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]model.RoomResponse, len(rooms))
	for i, room := range rooms {
		responses[i] = room.ToResponse()
	}
	c.JSON(http.StatusOK, responses)
}

// GetHotelAvailability godoc
// @Summary Get room availability for a hotel
// @Description Get availability for all rooms in a hotel for a date range
// @Tags hotels
// @Security ApiKeyAuth
// @Param id path string true "Hotel ID"
// @Param check_in query string true "Check-in date (YYYY-MM-DD)"
// @Param check_out query string true "Check-out date (YYYY-MM-DD)"
// @Produce json
// @Success 200 {array} model.AvailabilityResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/hotels/{id}/availability [get]
func (h *HotelHandler) GetHotelAvailability(c *gin.Context) {
	hotelID := c.Param("id")
	checkIn := c.Query("check_in")
	checkOut := c.Query("check_out")

	if checkIn == "" || checkOut == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "check_in and check_out query params are required"})
		return
	}

	rooms, err := h.svc.GetHotelRooms(c.Request.Context(), hotelID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hotel not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var allAvailability []model.AvailabilityResponse
	for _, room := range rooms {
		avail, err := h.roomSvc.GetRoomAvailability(c.Request.Context(), room.ID, checkIn, checkOut)
		if err != nil {
			continue
		}
		for _, a := range avail {
			allAvailability = append(allAvailability, a.ToResponse())
		}
	}

	c.JSON(http.StatusOK, allAvailability)
}
