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
	"receivable-service/internal/domain"
	"receivable-service/internal/repo/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type receivableService struct {
	q                 db.Querier
	publisher         *messaging.Publisher
	contactServiceURL string
}

func NewReceivableService(q db.Querier, publisher *messaging.Publisher) domain.ReceivableService {
	contactURL := os.Getenv("CONTACT_SERVICE_URL")
	if contactURL == "" {
		contactURL = "http://contact:8082"
	}
	return &receivableService{
		q:                 q,
		publisher:         publisher,
		contactServiceURL: contactURL,
	}
}

func (s *receivableService) CreateReceipt(ctx context.Context, req *domain.CreateReceiptRequest) (*domain.Receipt, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	// Validate customer exists via Contact Service (sync call)
	if err := s.validateCustomer(ctx, req.CustomerID); err != nil {
		return nil, err
	}

	customerID, _ := uuid.Parse(req.CustomerID)
	accountID, _ := uuid.Parse(req.AccountID)
	receiptID := uuid.New()

	params := db.CreateReceiptParams{
		ID:          receiptID,
		CustomerID:  customerID,
		AccountID:   accountID,
		Amount:      database.FloatToNumeric(req.Amount),
		Currency:    req.Currency,
		Description: database.StringToText(req.Description),
		Status:      string(domain.StatusDraft),
	}

	if err := s.q.CreateReceipt(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to create receipt", err.Error(), err, nil)
	}

	return &domain.Receipt{
		ID:          receiptID,
		CustomerID:  customerID,
		AccountID:   accountID,
		Amount:      req.Amount,
		Currency:    req.Currency,
		Description: req.Description,
		Status:      domain.StatusDraft,
	}, nil
}

func (s *receivableService) GetReceiptByID(ctx context.Context, id string) (*domain.Receipt, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid receipt ID", "not a valid UUID", err, nil)
	}

	row, err := s.q.GetReceiptByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "receipt not found", "no receipt with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get receipt", err.Error(), err, nil)
	}
	return rowToReceipt(row), nil
}

func (s *receivableService) ListReceipts(ctx context.Context) ([]domain.Receipt, error) {
	rows, err := s.q.ListReceipts(ctx)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to list receipts", err.Error(), err, nil)
	}

	receipts := make([]domain.Receipt, len(rows))
	for i, row := range rows {
		receipts[i] = *rowToReceipt(row)
	}
	return receipts, nil
}

func (s *receivableService) UpdateReceiptStatus(ctx context.Context, id string, req *domain.UpdateReceiptStatusRequest) (*domain.Receipt, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid receipt ID", "not a valid UUID", err, nil)
	}

	// Get existing receipt
	row, err := s.q.GetReceiptByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "receipt not found", "no receipt with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get receipt", err.Error(), err, nil)
	}

	// Validate status transition
	newStatus := domain.ReceiptStatus(req.Status)
	if !isValidStatusTransition(domain.ReceiptStatus(row.Status), newStatus) {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid status transition",
			fmt.Sprintf("cannot transition from %s to %s", row.Status, newStatus), nil, nil)
	}

	params := db.UpdateReceiptStatusParams{
		ID:     uid,
		Status: string(newStatus),
	}

	updatedRow, err := s.q.UpdateReceiptStatus(ctx, params)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to update status", err.Error(), err, nil)
	}

	receipt := rowToReceipt(updatedRow)

	// When confirmed, publish event to finance service
	if newStatus == domain.StatusConfirmed && s.publisher != nil {
		event := &events.ReceiptEvent{
			ReceiptID:   receipt.ID.String(),
			AccountID:   receipt.AccountID.String(),
			Amount:      receipt.Amount,
			CustomerID:  receipt.CustomerID.String(),
			Description: receipt.Description,
			EventType:   events.TopicReceivableReceipt,
		}
		if err := s.publisher.Publish(ctx, events.TopicReceivableReceipt, event); err != nil {
			log.Printf("WARNING: failed to publish receipt event: %v", err)
		}
	}

	return receipt, nil
}

func isValidStatusTransition(from, to domain.ReceiptStatus) bool {
	transitions := map[domain.ReceiptStatus][]domain.ReceiptStatus{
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

// validateCustomer calls the Contact Service to verify the customer exists
func (s *receivableService) validateCustomer(ctx context.Context, customerID string) error {
	url := fmt.Sprintf("%s/query", s.contactServiceURL)

	query := map[string]interface{}{
		"query": `query($id: ID!) { customer(id: $id) { id } }`,
		"variables": map[string]interface{}{
			"id": customerID,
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
		log.Printf("WARNING: could not validate customer with contact service: %v", err)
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
			Customer interface{} `json:"customer"`
		} `json:"data"`
		Errors []interface{} `json:"errors"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to decode graphql response", err.Error(), err, nil)
	}

	if len(gqlResp.Errors) > 0 {
		return errdomain.NewError(http.StatusBadRequest, "contact service returned graphql errors", "errors occurred during customer validation", nil, map[string]interface{}{"errors": gqlResp.Errors})
	}

	if gqlResp.Data.Customer == nil {
		return errdomain.NewError(http.StatusBadRequest, "customer not found",
			"the specified customer does not exist in the contact service", nil, nil)
	}

	return nil
}

// Helpers
func rowToReceipt(row db.Receipt) *domain.Receipt {
	return &domain.Receipt{
		ID:          row.ID,
		CustomerID:  row.CustomerID,
		AccountID:   row.AccountID,
		Amount:      database.NumericToFloat(row.Amount),
		Currency:    row.Currency,
		Description: database.TextToString(row.Description),
		Status:      domain.ReceiptStatus(row.Status),
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

// File ends here
