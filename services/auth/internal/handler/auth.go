package handler

import (
	"net/http"

	"auth-service/internal/domain"
	"common/errdomain"

	"github.com/labstack/echo/v4"
)

type authHandler struct {
	svc domain.AuthService
}

// NewAuthHandler initializes auth routes
func NewAuthHandler(g *echo.Group, svc domain.AuthService) {
	handler := &authHandler{svc: svc}

	g.POST("/auth/register", handler.Register)
	g.POST("/auth/login", handler.Login)
	g.POST("/auth/validate", handler.ValidateToken)

}

// Register handles user registration
// @Summary Register a new user
// @Description Register a new user with role
// @Tags auth
// @Accept json
// @Produce json
// @Param request body domain.RegisterRequest true "Registration details"
// @Success 201 {object} domain.User
// @Failure 400 {object} domain.ErrorResponse
// @Failure 409 {object} domain.ErrorResponse
// @Router /v1/auth/register [post]
func (h *authHandler) Register(c echo.Context) error {
	var req domain.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request body", err, nil)
	}

	user, err := h.svc.Register(c.Request().Context(), &req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, user)
}

// Login handles user login
// @Summary Login
// @Description Authenticate user and get JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body domain.LoginRequest true "Login credentials"
// @Success 200 {object} domain.TokenResponse
// @Failure 400 {object} domain.ErrorResponse
// @Failure 401 {object} domain.ErrorResponse
// @Router /v1/auth/login [post]
func (h *authHandler) Login(c echo.Context) error {
	var req domain.LoginRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request body", err, nil)
	}

	token, err := h.svc.Login(c.Request().Context(), &req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, token)
}

// ValidateToken validates a JWT token
// @Summary Validate token
// @Description Validate a JWT token and return claims
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer token"
// @Success 200 {object} domain.TokenClaims
// @Failure 401 {object} domain.ErrorResponse
// @Router /v1/auth/validate [post]
func (h *authHandler) ValidateToken(c echo.Context) error {
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return errdomain.NewError(http.StatusUnauthorized, "missing token", "authorization header is required", nil, nil)
	}

	// Strip "Bearer " prefix
	token := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		token = authHeader[7:]
	}

	claims, err := h.svc.ValidateToken(c.Request().Context(), token)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, claims)
}
