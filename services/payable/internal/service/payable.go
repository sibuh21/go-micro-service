package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"common/database"
	"common/errdomain"
	"common/events"
	"common/messaging"
	"payable-service/internal/domain"
	"payable-service/internal/repo/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type payableService struct {
	q                 db.Querier
	publisher         *messaging.Publisher
	contactServiceURL string
}

func NewPayableService(q db.Querier, publisher *messaging.Publisher) domain.PayableService {
	contactURL := os.Getenv("CONTACT_SERVICE_URL")
	if contactURL == "" {
		contactURL = "http://contact:8082"
	}
	return &payableService{
		q:                 q,
		publisher:         publisher,
		contactServiceURL: contactURL,
	}
}

func (s *payableService) CreatePayment(ctx context.Context, req *domain.CreatePaymentRequest) (*domain.Payment, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	// Validate vendor exists via Contact Service (sync call)
	if err := s.validateVendor(ctx, req.VendorID); err != nil {
		return nil, err
	}

	vendorID, _ := uuid.Parse(req.VendorID)
	accountID, _ := uuid.Parse(req.AccountID)
	paymentID := uuid.New()

	params := db.CreatePaymentParams{
		ID:          paymentID,
		VendorID:    vendorID,
		AccountID:   accountID,
		Amount:      database.FloatToNumeric(req.Amount),
		Currency:    req.Currency,
		Description: database.StringToText(req.Description),
		Status:      string(domain.StatusDraft),
	}

	if err := s.q.CreatePayment(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to create payment", err.Error(), err, nil)
	}

	return &domain.Payment{
		ID:          paymentID,
		VendorID:    vendorID,
		AccountID:   accountID,
		Amount:      req.Amount,
		Currency:    req.Currency,
		Description: req.Description,
		Status:      domain.StatusDraft,
	}, nil
}

func (s *payableService) GetPaymentByID(ctx context.Context, id string) (*domain.Payment, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid payment ID", "not a valid UUID", err, nil)
	}

	row, err := s.q.GetPaymentByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "payment not found", "no payment with this ID", err, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get payment", err.Error(), err, nil)
	}
	return rowToPayment(row), nil
}

func (s *payableService) ListPayments(ctx context.Context) ([]domain.Payment, error) {
	rows, err := s.q.ListPayments(ctx)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to list payments", err.Error(), err, nil)
	}

	payments := make([]domain.Payment, len(rows))
	for i, row := range rows {
		payments[i] = *rowToPayment(row)
	}
	return payments, nil
}

func (s *payableService) UpdatePaymentStatus(ctx context.Context, id string, req *domain.UpdatePaymentStatusRequest) (*domain.Payment, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid payment ID", "not a valid UUID", err, nil)
	}

	// Get existing payment
	row, err := s.q.GetPaymentByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "payment not found", "no payment with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get payment", err.Error(), err, nil)
	}

	// Validate status transition
	newStatus := domain.PaymentStatus(req.Status)
	if !isValidStatusTransition(domain.PaymentStatus(row.Status), newStatus) {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid status transition",
			fmt.Sprintf("cannot transition from %s to %s", row.Status, newStatus), nil, nil)
	}

	params := db.UpdatePaymentStatusParams{
		ID:     uid,
		Status: string(newStatus),
	}

	updatedRow, err := s.q.UpdatePaymentStatus(ctx, params)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to update status", err.Error(), err, nil)
	}

	payment := rowToPayment(updatedRow)

	// When confirmed, publish event to finance service
	if newStatus == domain.StatusConfirmed && s.publisher != nil {
		event := &events.ReceiptEvent{
			ReceiptID:   payment.ID.String(),
			AccountID:   payment.AccountID.String(),
			Amount:      payment.Amount,
			VendorID:    payment.VendorID.String(),
			Description: payment.Description,
			EventType:   events.TopicPayableReceipt,
		}
		if err := s.publisher.Publish(ctx, events.TopicPayableReceipt, event); err != nil {
			log.Printf("WARNING: failed to publish payment event: %v", err)
		}
	}

	return payment, nil
}

func isValidStatusTransition(from, to domain.PaymentStatus) bool {
	transitions := map[domain.PaymentStatus][]domain.PaymentStatus{
		domain.StatusDraft:     {domain.StatusConfirmed},
		domain.StatusConfirmed: {domain.StatusRecorded},
	}

	allowed, ok := transitions[from]
	if !ok {
		return false
	}

	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

func (s *payableService) validateVendor(ctx context.Context, vendorID string) error {
	url := fmt.Sprintf("%s/query", s.contactServiceURL)

	query := map[string]interface{}{
		"query": `query($id: ID!) { vendor(id: $id) { id } }`,
		"variables": map[string]interface{}{
			"id": vendorID,
		},
	}

	body, err := json.Marshal(query)
	if err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to marshal graphql query", err.Error(), err, nil)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to create request", err.Error(), err, nil)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("WARNING: could not validate vendor with contact service: %v", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return errdomain.NewError(http.StatusBadGateway, "contact service error",
			fmt.Sprintf("contact service returned status %d: %s", resp.StatusCode, string(respBody)), nil, nil)
	}

	var gqlResp struct {
		Data struct {
			Vendor interface{} `json:"vendor"`
		} `json:"data"`
		Errors []interface{} `json:"errors"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to decode graphql response", err.Error(), err, nil)
	}

	if len(gqlResp.Errors) > 0 {
		return errdomain.NewError(http.StatusBadRequest, "contact service returned graphql errors", "errors occurred during vendor validation", nil, map[string]interface{}{"errors": gqlResp.Errors})
	}

	if gqlResp.Data.Vendor == nil {
		return errdomain.NewError(http.StatusBadRequest, "vendor not found",
			"the specified vendor does not exist in the contact service", nil, nil)
	}

	return nil
}

// Helpers
func rowToPayment(row db.Payment) *domain.Payment {
	return &domain.Payment{
		ID:          row.ID,
		VendorID:    row.VendorID,
		AccountID:   row.AccountID,
		Amount:      database.NumericToFloat(row.Amount),
		Currency:    row.Currency,
		Description: database.TextToString(row.Description),
		Status:      domain.PaymentStatus(row.Status),
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}
