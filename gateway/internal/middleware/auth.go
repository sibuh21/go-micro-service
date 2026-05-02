package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"common/errdomain"
	"gateway/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// JWTClaims extracted from token
type JWTClaims struct {
	UserID   string `json:"user_id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Username string `json:"username"`
}

// JWTAuth validates JWT tokens from the Authorization header
func Authenticate(jwtSecret string) echo.MiddlewareFunc {

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Skip auth for public endpoints
			path := c.Request().URL.Path
			if strings.HasPrefix(path, "/v1/auth/login") ||
				strings.HasPrefix(path, "/v1/auth/register") ||
				path == "/health" ||
				path == "/contact-playground" ||
				strings.Contains(path, "/swagger") {
				return next(c)
			}

			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return errdomain.NewError(http.StatusUnauthorized, "missing authorization header", "", nil, nil)
			}

			tokenString := authHeader
			if strings.HasPrefix(authHeader, "Bearer ") {
				tokenString = authHeader[7:]
			}

			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				return errdomain.NewError(http.StatusUnauthorized, "invalid or expired token", "", err, nil)
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return errdomain.NewError(http.StatusUnauthorized, "invalid token claims", "", nil, nil)
			}

			// Set claims in context for downstream use
			c.Set("user_id", claims["user_id"])
			c.Set("email", claims["email"])
			c.Set("role", claims["role"])
			c.Set("username", claims["username"])

			// Forward claims as headers to backend services
			c.Request().Header.Set("X-User-ID", fmt.Sprint(claims["user_id"]))
			c.Request().Header.Set("X-User-Email", fmt.Sprint(claims["email"]))
			c.Request().Header.Set("X-User-Role", fmt.Sprint(claims["role"]))
			c.Request().Header.Set("X-User-Name", fmt.Sprint(claims["username"]))

			return next(c)
		}
	}
}

// CasbinAuthorize enforcing RBAC policies with Casbin
func CasbinAuthorize(e *config.Enforcer) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			// Skip auth for public endpoints
			path := ctx.Request().URL.Path
			if strings.HasPrefix(path, "/v1/auth/login") ||
				strings.HasPrefix(path, "/v1/auth/register") ||
				path == "/health" ||
				path == "/contact-playground" ||
				strings.Contains(path, "/swagger") {
				return next(ctx)
			}

			// Get the role that was set by the Authenticate middleware
			role, ok := ctx.Get("role").(string)
			if !ok || role == "" {
				return errdomain.NewError(http.StatusForbidden, "access denied", "no role found", nil, nil)
			}

			method := ctx.Request().Method

			// Check if the role is allowed to access the path with the method
			allowed, err := e.Enforce(role, path, method)
			if err != nil {
				return errdomain.NewError(http.StatusInternalServerError, "internal server error", "authorization error", err, nil)
			}
			if !allowed {
				return errdomain.NewError(http.StatusForbidden, "access denied", fmt.Sprintf("role '%s' cannot %s %s", role, method, path), nil, nil)
			}

			return next(ctx)
		}
	}
}
