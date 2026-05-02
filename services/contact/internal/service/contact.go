package service

import (
	"context"
	"net/http"

	"contact-service/internal/domain"
	"common/errdomain"
	"contact-service/internal/repo/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type contactService struct {
	q         db.Querier
	publisher domain.EventPublisher
}

func NewContactService(q db.Querier, publisher domain.EventPublisher) domain.ContactService {
	return &contactService{q: q, publisher: publisher}
}

// --- Customers ---

func (s *contactService) CreateCustomer(ctx context.Context, req *domain.CreateCustomerRequest) (*domain.Customer, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	customerID := uuid.New()
	params := db.CreateCustomerParams{
		ID:      customerID,
		Name:    req.Name,
		Email:   req.Email,
		Phone:   stringToText(req.Phone),
		Address: stringToText(req.Address),
	}

	if err := s.q.CreateCustomer(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to create customer", err.Error(), err, nil)
	}

	customer := &domain.Customer{
		ID:      customerID,
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
		Address: req.Address,
	}

	// Emit event
	if s.publisher != nil {
		_ = s.publisher.PublishContactEvent(ctx, &domain.ContactEvent{
			EventType:  "created",
			EntityType: "customer",
			EntityID:   customer.ID,
			Name:       customer.Name,
			Email:      customer.Email,
		})
	}

	return customer, nil
}

func (s *contactService) GetCustomerByID(ctx context.Context, id string) (*domain.Customer, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid customer ID", "not a valid UUID", err, nil)
	}

	row, err := s.q.GetCustomerByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "customer not found", "no customer with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get customer", err.Error(), err, nil)
	}
	return &domain.Customer{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		Phone:     textToString(row.Phone),
		Address:   textToString(row.Address),
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (s *contactService) ListCustomers(ctx context.Context) ([]domain.Customer, error) {
	rows, err := s.q.ListCustomers(ctx)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to list customers", err.Error(), err, nil)
	}

	customers := make([]domain.Customer, len(rows))
	for i, row := range rows {
		customers[i] = domain.Customer{
			ID:        row.ID,
			Name:      row.Name,
			Email:     row.Email,
			Phone:     textToString(row.Phone),
			Address:   textToString(row.Address),
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		}
	}
	return customers, nil
}

func (s *contactService) UpdateCustomer(ctx context.Context, id string, req *domain.UpdateCustomerRequest) (*domain.Customer, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid customer ID", "not a valid UUID", err, nil)
	}

	existing, err := s.q.GetCustomerByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "customer not found", "no customer with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get customer", err.Error(), err, nil)
	}

	params := db.UpdateCustomerParams{
		ID:      uid,
		Name:    existing.Name,
		Email:   existing.Email,
		Phone:   existing.Phone,
		Address: existing.Address,
	}

	if req.Name != nil {
		params.Name = *req.Name
	}
	if req.Email != nil {
		params.Email = *req.Email
	}
	if req.Phone != nil {
		params.Phone = stringToText(*req.Phone)
	}
	if req.Address != nil {
		params.Address = stringToText(*req.Address)
	}

	if err := s.q.UpdateCustomer(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to update customer", err.Error(), err, nil)
	}

	// Emit event
	if s.publisher != nil {
		_ = s.publisher.PublishContactEvent(ctx, &domain.ContactEvent{
			EventType:  "updated",
			EntityType: "customer",
			EntityID:   uid,
			Name:       params.Name,
			Email:      params.Email,
		})
	}

	return s.GetCustomerByID(ctx, id)
}

func (s *contactService) DeleteCustomer(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid customer ID", "not a valid UUID", err, nil)
	}

	if err := s.q.DeleteCustomer(ctx, uid); err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to delete customer", err.Error(), err, nil)
	}
	return nil
}

// --- Vendors ---

func (s *contactService) CreateVendor(ctx context.Context, req *domain.CreateVendorRequest) (*domain.Vendor, error) {
	if err := req.Validate(); err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "validation failed", err.Error(), err, nil)
	}

	vendorID := uuid.New()
	params := db.CreateVendorParams{
		ID:      vendorID,
		Name:    req.Name,
		Email:   req.Email,
		Phone:   stringToText(req.Phone),
		Address: stringToText(req.Address),
	}

	if err := s.q.CreateVendor(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to create vendor", err.Error(), err, nil)
	}

	vendor := &domain.Vendor{
		ID:      vendorID,
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
		Address: req.Address,
	}

	if s.publisher != nil {
		_ = s.publisher.PublishContactEvent(ctx, &domain.ContactEvent{
			EventType:  "created",
			EntityType: "vendor",
			EntityID:   vendor.ID,
			Name:       vendor.Name,
			Email:      vendor.Email,
		})
	}

	return vendor, nil
}

func (s *contactService) GetVendorByID(ctx context.Context, id string) (*domain.Vendor, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid vendor ID", "not a valid UUID", err, nil)
	}

	row, err := s.q.GetVendorByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "vendor not found", "no vendor with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get vendor", err.Error(), err, nil)
	}
	return &domain.Vendor{
		ID:        row.ID,
		Name:      row.Name,
		Email:     row.Email,
		Phone:     textToString(row.Phone),
		Address:   textToString(row.Address),
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}, nil
}

func (s *contactService) ListVendors(ctx context.Context) ([]domain.Vendor, error) {
	rows, err := s.q.ListVendors(ctx)
	if err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to list vendors", err.Error(), err, nil)
	}

	vendors := make([]domain.Vendor, len(rows))
	for i, row := range rows {
		vendors[i] = domain.Vendor{
			ID:        row.ID,
			Name:      row.Name,
			Email:     row.Email,
			Phone:     textToString(row.Phone),
			Address:   textToString(row.Address),
			CreatedAt: row.CreatedAt.Time,
			UpdatedAt: row.UpdatedAt.Time,
		}
	}
	return vendors, nil
}

func (s *contactService) UpdateVendor(ctx context.Context, id string, req *domain.UpdateVendorRequest) (*domain.Vendor, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errdomain.NewError(http.StatusBadRequest, "invalid vendor ID", "not a valid UUID", err, nil)
	}

	existing, err := s.q.GetVendorByID(ctx, uid)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errdomain.NewError(http.StatusNotFound, "vendor not found", "no vendor with this ID", nil, nil)
		}
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to get vendor", err.Error(), err, nil)
	}

	params := db.UpdateVendorParams{
		ID:      uid,
		Name:    existing.Name,
		Email:   existing.Email,
		Phone:   existing.Phone,
		Address: existing.Address,
	}

	if req.Name != nil {
		params.Name = *req.Name
	}
	if req.Email != nil {
		params.Email = *req.Email
	}
	if req.Phone != nil {
		params.Phone = stringToText(*req.Phone)
	}
	if req.Address != nil {
		params.Address = stringToText(*req.Address)
	}

	if err := s.q.UpdateVendor(ctx, params); err != nil {
		return nil, errdomain.NewError(http.StatusInternalServerError, "failed to update vendor", err.Error(), err, nil)
	}

	if s.publisher != nil {
		_ = s.publisher.PublishContactEvent(ctx, &domain.ContactEvent{
			EventType:  "updated",
			EntityType: "vendor",
			EntityID:   uid,
			Name:       params.Name,
			Email:      params.Email,
		})
	}

	return s.GetVendorByID(ctx, id)
}

func (s *contactService) DeleteVendor(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return errdomain.NewError(http.StatusBadRequest, "invalid vendor ID", "not a valid UUID", err, nil)
	}

	if err := s.q.DeleteVendor(ctx, uid); err != nil {
		return errdomain.NewError(http.StatusInternalServerError, "failed to delete vendor", err.Error(), err, nil)
	}
	return nil
}

// Helpers
func stringToText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func textToString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}
