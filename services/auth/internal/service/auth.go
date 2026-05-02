package service

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"auth-service/internal/domain"
	"common/errdomain"
	"auth-service/internal/repo/db"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	q         db.Querier
	jwtSecret []byte
}

func NewAuthService(q db.Querier, jwtSecret string) domain.AuthService {
	return &authService{
		q:         q,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *authService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	// Check if user already exists
	_, err := s.q.GetUserByEmail(ctx, req.Email)
	if err != nil && err != pgx.ErrNoRows {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to check existing user", err.Error(), err, nil)
	}
	if err == nil {
		return nil, errdomain.NewError(http.StatusConflict, "user already exists", "a user with this email already exists", nil, nil)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to hash password", err.Error(), err, nil)
	}

	userID := uuid.New()
	params := db.CreateUserParams{
		ID:       userID,
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     req.Role,
	}

	if err := s.q.CreateUser(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to create user", err.Error(), err, nil)
	}

	return &domain.User{
		ID:       userID,
		Username: req.Username,
		Email:    req.Email,
		Role:     domain.Role(req.Role),
	}, nil
}

func (s *authService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.TokenResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	u, err := s.q.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusUnauthorized, "invalid credentials", "email or password is incorrect", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get user", err.Error(), err, nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return nil, errdomain.NewError(http.StatusUnauthorized, "invalid credentials", "email or password is incorrect", err, nil)
	}

	// Generate JWT
	expiresIn := int64(24 * 3600) // 24 hours
	claims := jwt.MapClaims{
		"user_id":  u.ID.String(),
		"email":    u.Email,
		"role":     u.Role,
		"username": u.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to generate token", err.Error(), err, nil)
	}

	return &domain.TokenResponse{
		AccessToken: tokenString,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	}, nil
}

func (s *authService) ValidateToken(ctx context.Context, tokenString string) (*domain.TokenClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, errdomain.NewError(http.StatusUnauthorized, "invalid token", err.Error(), err, nil)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errdomain.NewError(http.StatusUnauthorized, "invalid token", "token claims are invalid", nil, nil)
	}

	return &domain.TokenClaims{
		UserID:   claims["user_id"].(string),
		Email:    claims["email"].(string),
		Role:     claims["role"].(string),
		Username: claims["username"].(string),
	}, nil
}
