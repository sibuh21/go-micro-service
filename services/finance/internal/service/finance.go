package service

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"common/database"
	"common/errdomain"
	"common/events"
	"finance-service/internal/domain"
	"finance-service/internal/repo/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type financeService struct {
	q db.Querier
}

func NewFinanceService(q db.Querier) domain.FinanceService {
	return &financeService{q: q}
}

// --- Accounts ---

func (s *financeService) CreateAccount(ctx context.Context, req *domain.CreateAccountRequest) (*domain.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	accountID := uuid.New()
	params := db.CreateAccountParams{
		ID:       accountID,
		Name:     req.Name,
		Balance:  database.FloatToNumeric(0),
		Currency: req.Currency,
	}

	if err := s.q.CreateAccount(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to create account", err.Error(), err, nil)
	}

	return &domain.Account{
		ID:       accountID,
		Name:     req.Name,
		Balance:  0,
		Currency: req.Currency,
	}, nil
}

func (s *financeService) GetAccountByID(ctx context.Context, id string) (*domain.Account, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid account ID", "not a valid UUID", err, nil)
	}

	row, err := s.q.GetAccountByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "account not found", "no account with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get account", err.Error(), err, nil)
	}
	return &domain.Account{
		ID:        row.ID,
		Name:      row.Name,
		Balance:   database.NumericToFloat(row.Balance),
		Currency:  row.Currency,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (s *financeService) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	rows, err := s.q.ListAccounts(ctx)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to list accounts", err.Error(), err, nil)
	}

	accounts := make([]domain.Account, len(rows))
	for i, row := range rows {
		accounts[i] = domain.Account{
			ID:        row.ID,
			Name:      row.Name,
			Balance:   database.NumericToFloat(row.Balance),
			Currency:  row.Currency,
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		}
	}
	return accounts, nil
}

func (s *financeService) UpdateAccount(ctx context.Context, id string, req *domain.UpdateAccountRequest) (*domain.Account, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid account ID", "not a valid UUID", err, nil)
	}

	params := db.UpdateAccountParams{
		ID: uid,
	}

	if req.Name != nil {
		params.Name = *req.Name
	} else {
		existing, err := s.q.GetAccountByID(ctx, uid)
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, errdomain.NewError(http.StatusNotFound, "account not found", "no account with this ID", nil, nil)
			}
			return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get account", err.Error(), err, nil)
		}
		params.Name = existing.Name
	}

	if err := s.q.UpdateAccount(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to update account", err.Error(), err, nil)
	}

	return s.GetAccountByID(ctx, id)
}

func (s *financeService) DeleteAccount(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid account ID", "not a valid UUID", err, nil)
	}

	if err := s.q.DeleteAccount(ctx, uid); err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to delete account", err.Error(), err, nil)
	}
	return nil
}

func (s *financeService) GetTransactions(ctx context.Context, accountID string, page, pageSize int) (*domain.PaginatedTransactions, error) {
	uid, err := uuid.Parse(accountID)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid account ID", "not a valid UUID", err, nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	total, err := s.q.CountTransactionsByAccountID(ctx, uid)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to count transactions", err.Error(), err, nil)
	}

	listParams := db.ListTransactionsByAccountIDParams{
		AccountID: uid,
		Limit:     int32(pageSize),
		Offset:    int32(offset),
	}

	rows, err := s.q.ListTransactionsByAccountID(ctx, listParams)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to list transactions", err.Error(), err, nil)
	}

	transactions := make([]domain.Transaction, len(rows))
	for i, row := range rows {
		transactions[i] = domain.Transaction{
			ID:              row.ID,
			AccountID:       row.AccountID,
			Amount:          database.NumericToFloat(row.Amount),
			TransactionType: domain.TransactionType(row.TransactionType),
			ReferenceID:     row.ReferenceID,
			ReferenceType:   row.ReferenceType,
			Description:     database.TextToString(row.Description),
			CreatedAt:       row.CreatedAt.Time,
		}
	}

	return &domain.PaginatedTransactions{
		Transactions: transactions,
		Total:        total,
		Page:         page,
		PageSize:     pageSize,
	}, nil
}

// ProcessReceiptEvent processes incoming events from Receivable/Payable services
func (s *financeService) ProcessReceiptEvent(ctx context.Context, event *events.ReceiptEvent) error {
	receiptID, err := uuid.Parse(event.ReceiptID)
	if err != nil {
		return fmt.Errorf("invalid receipt ID: %w", err)
	}

	accountID, err := uuid.Parse(event.AccountID)
	if err != nil {
		return fmt.Errorf("invalid account ID: %w", err)
	}

	// Idempotency: check if this receipt was already processed
	exists, err := s.q.CheckIdempotencyKey(ctx, receiptID)
	if err != nil {
		return fmt.Errorf("failed to check idempotency: %w", err)
	}
	if exists {
		log.Printf("Receipt %s already processed, skipping", event.ReceiptID)
		return nil
	}

	// Verify account exists
	_, err = s.q.GetAccountByID(ctx, accountID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("account %s not found", event.AccountID)
		}
		return fmt.Errorf("failed to get account: %w", err)
	}

	var txType domain.TransactionType
	var refType string
	var balanceChange float64

	switch event.EventType {
	case "receivable.payment.receipt":
		txType = domain.TransactionTypeCredit
		refType = "receivable"
		balanceChange = event.Amount // Increase
	case "payable.payment.receipt":
		txType = domain.TransactionTypeDebit
		refType = "payable"
		balanceChange = -event.Amount // Decrease
	default:
		return fmt.Errorf("unknown event type: %s", event.EventType)
	}

	// Record transaction
	txParams := db.CreateTransactionParams{
		ID:              uuid.New(),
		AccountID:       accountID,
		Amount:          database.FloatToNumeric(event.Amount),
		TransactionType: string(txType),
		ReferenceID:     receiptID,
		ReferenceType:   refType,
		Description:     database.StringToText(event.Description),
	}

	if err := s.q.CreateTransaction(ctx, txParams); err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	// Update account balance
	balanceParams := db.UpdateAccountBalanceParams{
		ID:      accountID,
		Balance: database.FloatToNumeric(balanceChange),
	}

	if err := s.q.UpdateAccountBalance(ctx, balanceParams); err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	log.Printf("Processed %s event: receipt=%s account=%s amount=%.2f", event.EventType, event.ReceiptID, event.AccountID, event.Amount)
	return nil
}

// Helpers// File ends here
