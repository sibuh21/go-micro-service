package handler

import (
	"net/http"
	"strconv"

	"finance-service/internal/domain"
	"common/errdomain"

	"github.com/labstack/echo/v4"
)

type financeHandler struct {
	svc domain.FinanceService
}

func NewFinanceHandler(g *echo.Group, svc domain.FinanceService) {
	h := &financeHandler{svc: svc}

	g.POST("/accounts", h.CreateAccount)
	g.GET("/accounts", h.ListAccounts)
	g.GET("/accounts/:id", h.GetAccountByID)
	g.PUT("/accounts/:id", h.UpdateAccount)
	g.DELETE("/accounts/:id", h.DeleteAccount)
	g.GET("/accounts/:id/transactions", h.GetTransactions)

}

// CreateAccount creates a new account
// @Summary Create account
// @Tags accounts
// @Accept json
// @Produce json
// @Param account body domain.CreateAccountRequest true "Account details"
// @Success 201 {object} domain.Account
// @Router /v1/accounts [post]
func (h *financeHandler) CreateAccount(c echo.Context) error {
	var req domain.CreateAccountRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request", err, nil)
	}
	account, err := h.svc.CreateAccount(c.Request().Context(), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, account)
}

// GetAccountByID retrieves an account
// @Summary Get account by ID
// @Tags accounts
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} domain.Account
// @Router /v1/accounts/{id} [get]
func (h *financeHandler) GetAccountByID(c echo.Context) error {
	account, err := h.svc.GetAccountByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, account)
}

// ListAccounts lists all accounts
// @Summary List accounts
// @Tags accounts
// @Produce json
// @Success 200 {array} domain.Account
// @Router /v1/accounts [get]
func (h *financeHandler) ListAccounts(c echo.Context) error {
	accounts, err := h.svc.ListAccounts(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, accounts)
}

// UpdateAccount updates an account
// @Summary Update account
// @Tags accounts
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param account body domain.UpdateAccountRequest true "Fields to update"
// @Success 200 {object} domain.Account
// @Router /v1/accounts/{id} [put]
func (h *financeHandler) UpdateAccount(c echo.Context) error {
	var req domain.UpdateAccountRequest
	if err := c.Bind(&req); err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid request body", "failed to bind request", err, nil)
	}
	account, err := h.svc.UpdateAccount(c.Request().Context(), c.Param("id"), &req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, account)
}

// DeleteAccount deletes an account
// @Summary Delete account
// @Tags accounts
// @Param id path string true "Account ID"
// @Success 204
// @Router /v1/accounts/{id} [delete]
func (h *financeHandler) DeleteAccount(c echo.Context) error {
	if err := h.svc.DeleteAccount(c.Request().Context(), c.Param("id")); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

// GetTransactions returns paginated transaction history
// @Summary Get transaction history
// @Tags accounts
// @Produce json
// @Param id path string true "Account ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} domain.PaginatedTransactions
// @Router /v1/accounts/{id}/transactions [get]
func (h *financeHandler) GetTransactions(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))

	result, err := h.svc.GetTransactions(c.Request().Context(), c.Param("id"), page, pageSize)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}
