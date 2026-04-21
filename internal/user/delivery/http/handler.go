package http

import (
	"go-micro-logistic/internal/user/domain"
	"go-micro-logistic/pkg/response"
	"net/http"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	usecase domain.UserUseCase
}

func NewUserHandler(e *echo.Group, uc domain.UserUseCase) {
	handler := &UserHandler{usecase: uc}
	e.POST("/register", handler.Register)
	e.POST("/login", handler.Login)
}

type registerReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (h *UserHandler) Register(c echo.Context) error {
	var req registerReq
	if err := c.Bind(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid request", "ERR_BAD_REQUEST", "")
	}

	if err := h.usecase.Register(c.Request().Context(), req.Name, req.Email, req.Password, req.Role); err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, err.Error(), "ERR_INTERNAL", "")
	}

	return response.SuccessResponse(c, http.StatusCreated, "User registered successfully", nil, "")
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) Login(c echo.Context) error {
	var req loginReq
	if err := c.Bind(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid request", "ERR_BAD_REQUEST", "")
	}

	token, err := h.usecase.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return response.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials", "ERR_UNAUTHORIZED", "")
	}

	return response.SuccessResponse(c, http.StatusOK, "Login successful", map[string]string{"token": token}, "")
}
