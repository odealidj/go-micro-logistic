package http

import (
	"go-micro-logistic/internal/shipment/domain"
	"go-micro-logistic/pkg/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

type ShipmentHandler struct {
	usecase domain.ShipmentUseCase
}

func NewShipmentHandler(e *echo.Group, uc domain.ShipmentUseCase) {
	handler := &ShipmentHandler{usecase: uc}
	e.POST("", handler.CreateShipment)
}

type createShipmentReq struct {
	SenderName      string  `json:"sender_name"`
	ReceiverName    string  `json:"receiver_name"`
	ReceiverAddress string  `json:"receiver_address"`
	Weight          float64 `json:"weight"`
}

func (h *ShipmentHandler) CreateShipment(c echo.Context) error {
	token := c.Request().Header.Get("Authorization")
	if token == "" {
		return response.ErrorResponse(c, http.StatusUnauthorized, "Missing token", "ERR_UNAUTH", "")
	}

	var req createShipmentReq
	if err := c.Bind(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid request", "ERR_BAD_REQ", "")
	}

	traceID := c.Get("trace_id").(string)
	shipment, err := h.usecase.CreateShipment(c.Request().Context(), token, req.SenderName, req.ReceiverName, req.ReceiverAddress, req.Weight, traceID)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, err.Error(), "ERR_INTERNAL", "")
	}

	return response.SuccessResponse(c, http.StatusCreated, "Shipment created", shipment, traceID)
}
