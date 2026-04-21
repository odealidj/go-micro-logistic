package response

import (
	"github.com/labstack/echo/v4"
)

func SuccessResponse(c echo.Context, status int, message string, data interface{}, traceID string) error {
	return c.JSON(status, map[string]interface{}{
		"status":   "success",
		"message":  message,
		"data":     data,
		"trace_id": traceID,
	})
}

func ErrorResponse(c echo.Context, status int, message string, errorCode string, traceID string) error {
	return c.JSON(status, map[string]interface{}{
		"status":     "error",
		"message":    message,
		"error_code": errorCode,
		"trace_id":   traceID,
	})
}
