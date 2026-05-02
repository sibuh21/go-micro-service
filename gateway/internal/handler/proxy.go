package handler

import (
	"fmt"
	"gateway/config"
	"common/errdomain"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// ServiceConfig maps route prefixes to backend service URLs
type ServiceConfig struct {
	PathPrefix string
	TargetURL  string
}

// ProxyHandler handles reverse proxy routing to backend services
type ProxyHandler struct {
	services []ServiceConfig
	client   *http.Client
	logger   *slog.Logger
}

func NewProxyHandler(e *echo.Echo, cfg config.Config, logger *slog.Logger) *ProxyHandler {

	handler := &ProxyHandler{
		services: func() []ServiceConfig {
			var services []ServiceConfig
			for _, svc := range cfg.Services {
				services = append(services, ServiceConfig{
					PathPrefix: svc.Prefix,
					TargetURL:  svc.URL,
				})
			}
			return services
		}(),
		client: &http.Client{
			Timeout: cfg.Server.RequestTimeout,
		},
		logger: logger,
	}

	// Register routes for each service from config
	for _, svc := range cfg.Services {
		e.Any(svc.Prefix, handler.Proxy)
		e.Any(svc.Prefix+"/*", handler.Proxy)
	}

	return handler
}

func (h *ProxyHandler) Proxy(c echo.Context) error {
	path := c.Request().URL.Path

	// Find matching service
	var targetURL string
	for _, svc := range h.services {
		if strings.HasPrefix(path, svc.PathPrefix) {
			targetURL = svc.TargetURL
			break
		}
	}

	if targetURL == "" {
		return errdomain.NewError(http.StatusNotFound, "no service found for this path", fmt.Sprintf("path: %s", path), nil, nil)
	}

	// Build the proxy URL
	proxyURL := fmt.Sprintf("%s%s", targetURL, path)
	if c.Request().URL.RawQuery != "" {
		proxyURL += "?" + c.Request().URL.RawQuery
	}

	// Create proxy request
	proxyReq, err := http.NewRequestWithContext(
		c.Request().Context(),
		c.Request().Method,
		proxyURL,
		c.Request().Body,
	)
	if err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to create proxy request", "", err, nil)
	}

	// Copy headers
	for key, values := range c.Request().Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Add request ID for tracing
	requestID := c.Response().Header().Get(echo.HeaderXRequestID)
	if requestID != "" {
		proxyReq.Header.Set("X-Request-ID", requestID)
	}

	h.logger.Info("proxying request",
		slog.String("method", c.Request().Method),
		slog.String("path", path),
		slog.String("target", proxyURL),
	)

	// Execute proxy request
	resp, err := h.client.Do(proxyReq)
	if err != nil {
		return errdomain.NewError(http.StatusBadGateway, "service unavailable", err.Error(), err, nil)
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Response().Header().Add(key, value)
		}
	}

	// Copy response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to read response from service", "", err, nil)
	}

	return c.Blob(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}
