package domain

import (
	"context"
	"errors"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// isUUID is a custom ozzo validation rule using validation.By
var isUUID = validation.By(func(value interface{}) error {
	s, _ := value.(string)
	if s == "" {
		return nil // let Required handle empty
	}
	if _, err := uuid.Parse(s); err != nil {
		return errors.New("must be a valid UUID")
	}
	return nil
})

type ReceiptStatus string

const (
	StatusDraft     ReceiptStatus = "DRAFT"
	StatusConfirmed ReceiptStatus = "CONFIRMED"
	StatusRecorded  ReceiptStatus = "RECORDED"
)

// Receipt represents a customer payment receipt
type Receipt struct {
	ID          uuid.UUID     `json:"id"`
	CustomerID  uuid.UUID     `json:"customer_id"`
	AccountID   uuid.UUID     `json:"account_id"`
	Amount      float64       `json:"amount"`
	Currency    string        `json:"currency"`
	Description string        `json:"description"`
	Status      ReceiptStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type CreateReceiptRequest struct {
	CustomerID  string  `json:"customer_id"`
	AccountID   string  `json:"account_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Description string  `json:"description"`
}

func (r CreateReceiptRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.CustomerID, validation.Required.Error("customer_id is required"), isUUID),
		validation.Field(&r.AccountID, validation.Required.Error("account_id is required"), isUUID),
		validation.Field(&r.Amount, validation.Required.Error("amount is required"), validation.Min(0.01)),
		validation.Field(&r.Currency, validation.Required.Error("currency is required"), validation.In("ETB", "USD")),
	)
}

type UpdateReceiptStatusRequest struct {
	Status string `json:"status"`
}

func (r UpdateReceiptStatusRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Status, validation.Required, validation.In("CONFIRMED", "RECORDED")),
	)
}

// Interfaces
type ReceivableService interface {
	CreateReceipt(ctx context.Context, req *CreateReceiptRequest) (*Receipt, error)
	GetReceiptByID(ctx context.Context, id string) (*Receipt, error)
	ListReceipts(ctx context.Context) ([]Receipt, error)
	UpdateReceiptStatus(ctx context.Context, id string, req *UpdateReceiptStatusRequest) (*Receipt, error)
}

type ReceivableHandler interface {
	CreateReceipt(c echo.Context) error
	GetReceiptByID(c echo.Context) error
	ListReceipts(c echo.Context) error
	UpdateReceiptStatus(c echo.Context) error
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
