package domain

import (
	"context"
	"errors"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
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

type PaymentStatus string

const (
	StatusDraft     PaymentStatus = "DRAFT"
	StatusConfirmed PaymentStatus = "CONFIRMED"
	StatusRecorded  PaymentStatus = "RECORDED"
)

// Payment represents a vendor payment receipt
type Payment struct {
	ID          uuid.UUID     `json:"id"`
	VendorID    uuid.UUID     `json:"vendor_id"`
	AccountID   uuid.UUID     `json:"account_id"`
	Amount      float64       `json:"amount"`
	Currency    string        `json:"currency"`
	Description string        `json:"description"`
	Status      PaymentStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type CreatePaymentRequest struct {
	VendorID    string  `json:"vendor_id"`
	AccountID   string  `json:"account_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Description string  `json:"description"`
}

func (r CreatePaymentRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.VendorID, validation.Required.Error("vendor_id is required"), isUUID),
		validation.Field(&r.AccountID, validation.Required.Error("account_id is required"), isUUID),
		validation.Field(&r.Amount, validation.Required.Error("amount is required"), validation.Min(0.01)),
		validation.Field(&r.Currency, validation.Required.Error("currency is required"), validation.In("ETB", "USD")),
	)
}

type UpdatePaymentStatusRequest struct {
	Status string `json:"status"`
}

func (r UpdatePaymentStatusRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Status, validation.Required, validation.In("CONFIRMED", "RECORDED")),
	)
}

// Interfaces
type PayableService interface {
	CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*Payment, error)
	GetPaymentByID(ctx context.Context, id string) (*Payment, error)
	ListPayments(ctx context.Context) ([]Payment, error)
	UpdatePaymentStatus(ctx context.Context, id string, req *UpdatePaymentStatusRequest) (*Payment, error)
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
