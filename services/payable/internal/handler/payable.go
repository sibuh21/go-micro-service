package handler

import (
	"net/http"

	"payable-service/internal/domain"
	"common/errdomain"

	"github.com/labstack/echo/v4"
)

type payableHandler struct {
	svc domain.PayableService
}

func NewPayableHandler(g *echo.Group, svc domain.PayableService) {
	h := &payableHandler{svc: svc}

	g.POST("/payments", h.CreatePayment)
	g.GET("/payments", h.ListPayments)
	g.GET("/payments/:id", h.GetPaymentByID)
	g.PATCH("/payments/:id/status", h.UpdatePaymentStatus)

}

// CreatePayment creates a new vendor payment
// @Summary Create vendor payment
// @Tags payments
// @Accept json
// @Produce json
// @Param payment body domain.CreatePaymentRequest true "Payment details"
// @Success 201 {object} domain.Payment
// @Router /v1/payments [post]
func (h *payableHandler) CreatePayment(c echo.Context) error {
	var req domain.CreatePaymentRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request", err, nil)
	}
	payment, err := h.svc.CreatePayment(c.Request().Context(), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, payment)
}

// GetPaymentByID retrieves a payment
// @Summary Get payment by ID
// @Tags payments
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} domain.Payment
// @Router /v1/payments/{id} [get]
func (h *payableHandler) GetPaymentByID(c echo.Context) error {
	payment, err := h.svc.GetPaymentByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, payment)
}

// ListPayments lists all payments
// @Summary List vendor payments
// @Tags payments
// @Produce json
// @Success 200 {array} domain.Payment
// @Router /v1/payments [get]
func (h *payableHandler) ListPayments(c echo.Context) error {
	payments, err := h.svc.ListPayments(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, payments)
}

// UpdatePaymentStatus updates payment status (DRAFT → CONFIRMED → RECORDED)
// @Summary Update payment status
// @Tags payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param status body domain.UpdatePaymentStatusRequest true "New status"
// @Success 200 {object} domain.Payment
// @Router /v1/payments/{id}/status [patch]
func (h *payableHandler) UpdatePaymentStatus(c echo.Context) error {
	var req domain.UpdatePaymentStatusRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request", err, nil)
	}
	payment, err := h.svc.UpdatePaymentStatus(c.Request().Context(), c.Param("id"), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, payment)
}
