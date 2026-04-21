package http

import (
	"go-micro-logistic/internal/tracking/domain"
	"go-micro-logistic/pkg/logger"
	"go-micro-logistic/pkg/response"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
)

type TrackingHandler struct {
	usecase domain.TrackingUseCase
}

func NewTrackingHandler(e *echo.Group, uc domain.TrackingUseCase) {
	handler := &TrackingHandler{usecase: uc}
	e.GET("/trackings/:tracking_number", handler.GetTracking)
	e.POST("/trackings/:tracking_number/update", handler.UpdateTrackingStatus)
}

func (h *TrackingHandler) GetTracking(c echo.Context) error {
	trackingNumber := c.Param("tracking_number")
	
	tracking, err := h.usecase.GetTracking(c.Request().Context(), trackingNumber)
	if err != nil {
		logger.Log.Error("Failed to get tracking", zap.Error(err))
		return response.ErrorResponse(c, http.StatusNotFound, "Tracking not found", "ERR_NOT_FOUND", "")
	}

	return response.SuccessResponse(c, http.StatusOK, "Success", tracking, "")
}

type updateTrackingReq struct {
	Status       string  `json:"status"`
	LocationName string  `json:"location_name"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Description  string  `json:"description"`
}

func (h *TrackingHandler) UpdateTrackingStatus(c echo.Context) error {
	trackingNumber := c.Param("tracking_number")
	
	var req updateTrackingReq
	if err := c.Bind(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid request", "ERR_BAD_REQUEST", "")
	}

	err := h.usecase.UpdateTrackingStatus(c.Request().Context(), trackingNumber, req.Status, req.LocationName, req.Latitude, req.Longitude, req.Description)
	if err != nil {
		logger.Log.Error("Failed to update tracking status", zap.Error(err))
		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update tracking", "ERR_INTERNAL", "")
	}

	return response.SuccessResponse(c, http.StatusOK, "Tracking updated", nil, "")
}
