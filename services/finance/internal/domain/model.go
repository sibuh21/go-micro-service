package domain

import (
	"context"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"common/events"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// TransactionType represents debit or credit
type TransactionType string

const (
	TransactionTypeCredit TransactionType = "CREDIT" // Receivable: increase balance
	TransactionTypeDebit  TransactionType = "DEBIT"  // Payable: decrease balance
)

// Account entity
type Account struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Transaction history entry
type Transaction struct {
	ID              uuid.UUID       `json:"id"`
	AccountID       uuid.UUID       `json:"account_id"`
	Amount          float64         `json:"amount"`
	TransactionType TransactionType `json:"transaction_type"`
	ReferenceID     uuid.UUID       `json:"reference_id"`   // receipt or payment ID
	ReferenceType   string          `json:"reference_type"` // "receivable" or "payable"
	Description     string          `json:"description"`
	CreatedAt       time.Time       `json:"created_at"`
}

// Request types
type CreateAccountRequest struct {
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

func (r CreateAccountRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required.Error("name is required")),
		validation.Field(&r.Currency, validation.Required.Error("currency is required"), validation.In("ETB", "USD")),
	)
}

type UpdateAccountRequest struct {
	Name *string `json:"name"`
}


// PaginatedTransactions for paginated response
type PaginatedTransactions struct {
	Transactions []Transaction `json:"transactions"`
	Total        int64         `json:"total"`
	Page         int           `json:"page"`
	PageSize     int           `json:"page_size"`
}

// Interfaces
type FinanceService interface {
	CreateAccount(ctx context.Context, req *CreateAccountRequest) (*Account, error)
	GetAccountByID(ctx context.Context, id string) (*Account, error)
	ListAccounts(ctx context.Context) ([]Account, error)
	UpdateAccount(ctx context.Context, id string, req *UpdateAccountRequest) (*Account, error)
	DeleteAccount(ctx context.Context, id string) error
	GetTransactions(ctx context.Context, accountID string, page, pageSize int) (*PaginatedTransactions, error)
	ProcessReceiptEvent(ctx context.Context, event *events.ReceiptEvent) error
}

type FinanceHandler interface {
	CreateAccount(c echo.Context) error
	GetAccountByID(c echo.Context) error
	ListAccounts(c echo.Context) error
	UpdateAccount(c echo.Context) error
	DeleteAccount(c echo.Context) error
	GetTransactions(c echo.Context) error
}
type Config struct {
	Server struct {
		Port           string        `mapstructure:"port"`
		ReadTimeout    time.Duration `mapstructure:"read_timeout"`
		WriteTimeout   time.Duration `mapstructure:"write_timeout"`
		IdleTimeout    time.Duration `mapstructure:"idle_timeout"`
		RequestTimeout time.Duration `mapstructure:"request_timeout"`
	} `mapstructure:"server"`
	Database struct {
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		Host     string `mapstructure:"host"`
		Port     string `mapstructure:"port"`
		Name     string `mapstructure:"name"`
	} `mapstructure:"database"`
	RabbitMQ struct {
		URL string `mapstructure:"url"`
	} `mapstructure:"rabbitmq"`
}
