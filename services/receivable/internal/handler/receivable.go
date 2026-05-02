package handler

import (
	"net/http"

	"receivable-service/internal/domain"
	"common/errdomain"

	"github.com/labstack/echo/v4"
)

type receivableHandler struct {
	svc domain.ReceivableService
}

func NewReceivableHandler(g *echo.Group, svc domain.ReceivableService) {
	h := &receivableHandler{svc: svc}

	g.POST("/receipts", h.CreateReceipt)
	g.GET("/receipts", h.ListReceipts)
	g.GET("/receipts/:id", h.GetReceiptByID)
	g.PATCH("/receipts/:id/status", h.UpdateReceiptStatus)

}

// CreateReceipt creates a new receipt
// @Summary Create receipt of payment
// @Tags receipts
// @Accept json
// @Produce json
// @Param receipt body domain.CreateReceiptRequest true "Receipt details"
// @Success 201 {object} domain.Receipt
// @Router /v1/receipts [post]
func (h *receivableHandler) CreateReceipt(c echo.Context) error {
	var req domain.CreateReceiptRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request", err, nil)
	}
	receipt, err := h.svc.CreateReceipt(c.Request().Context(), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, receipt)
}

// GetReceiptByID retrieves a receipt
// @Summary Get receipt by ID
// @Tags receipts
// @Produce json
// @Param id path string true "Receipt ID"
// @Success 200 {object} domain.Receipt
// @Router /v1/receipts/{id} [get]
func (h *receivableHandler) GetReceiptByID(c echo.Context) error {
	receipt, err := h.svc.GetReceiptByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, receipt)
}

// ListReceipts lists all receipts
// @Summary List receipts
// @Tags receipts
// @Produce json
// @Success 200 {array} domain.Receipt
// @Router /v1/receipts [get]
func (h *receivableHandler) ListReceipts(c echo.Context) error {
	receipts, err := h.svc.ListReceipts(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, receipts)
}

// UpdateReceiptStatus updates receipt status (DRAFT → CONFIRMED → RECORDED)
// @Summary Update receipt status
// @Tags receipts
// @Accept json
// @Produce json
// @Param id path string true "Receipt ID"
// @Param status body domain.UpdateReceiptStatusRequest true "New status"
// @Success 200 {object} domain.Receipt
// @Router /v1/receipts/{id}/status [patch]
func (h *receivableHandler) UpdateReceiptStatus(c echo.Context) error {
	var req domain.UpdateReceiptStatusRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request", err, nil)
	}
	receipt, err := h.svc.UpdateReceiptStatus(c.Request().Context(), c.Param("id"), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, receipt)
}
