package lease

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"rentflow/backend/internal/auth"
	"rentflow/backend/pkg/middleware"
)

type Service interface {
	Create(ctx context.Context, req CreateInput) (*Lease, error)
	Get(ctx context.Context, id string) (*Lease, error)
	List(ctx context.Context, propertyID string) ([]Lease, error)
	UpdateStatus(ctx context.Context, id, leaseStatus string) (*Lease, error)
}

type CreateInput struct {
	PropertyID  string
	TenantEmail string
	RentAmount  string
	PaymentDay  int32
	StartDate   string // YYYY-MM-DD
}

type svc struct {
	repo     Repository
	authRepo auth.Repository
}

func NewService(repo Repository, authRepo auth.Repository) Service {
	return &svc{repo: repo, authRepo: authRepo}
}

func (s *svc) Create(ctx context.Context, req CreateInput) (*Lease, error) {
	if middleware.RoleFromCtx(ctx) != "landlord" {
		return nil, status.Error(codes.PermissionDenied, "only landlords can create leases")
	}
	if req.PropertyID == "" || req.TenantEmail == "" || req.RentAmount == "" {
		return nil, status.Error(codes.InvalidArgument, "property_id, tenant_email, and rent_amount are required")
	}
	if req.PaymentDay < 1 || req.PaymentDay > 28 {
		return nil, status.Error(codes.InvalidArgument, "payment_day must be between 1 and 28")
	}

	tenant, err := s.authRepo.FindUserByEmail(ctx, req.TenantEmail)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if tenant == nil {
		return nil, status.Error(codes.NotFound, "tenant not found")
	}
	if tenant.Role != "tenant" {
		return nil, status.Error(codes.InvalidArgument, "user is not a tenant")
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "start_date must be YYYY-MM-DD")
	}

	return s.repo.Insert(ctx, &Lease{
		PropertyID: req.PropertyID,
		TenantID:   tenant.ID,
		RentAmount: req.RentAmount,
		PaymentDay: req.PaymentDay,
		StartDate:  startDate,
	})
}

func (s *svc) Get(ctx context.Context, id string) (*Lease, error) {
	l, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if l == nil {
		return nil, status.Error(codes.NotFound, "lease not found")
	}
	userID := middleware.UserIDFromCtx(ctx)
	role := middleware.RoleFromCtx(ctx)
	if role == "tenant" && l.TenantID != userID {
		return nil, status.Error(codes.PermissionDenied, "access denied")
	}
	return l, nil
}

func (s *svc) List(ctx context.Context, propertyID string) ([]Lease, error) {
	userID := middleware.UserIDFromCtx(ctx)
	role := middleware.RoleFromCtx(ctx)
	if role == "tenant" {
		return s.repo.ListByTenant(ctx, userID)
	}
	return s.repo.ListByLandlord(ctx, userID, propertyID)
}

func (s *svc) UpdateStatus(ctx context.Context, id, leaseStatus string) (*Lease, error) {
	if middleware.RoleFromCtx(ctx) != "landlord" {
		return nil, status.Error(codes.PermissionDenied, "only landlords can update lease status")
	}
	if leaseStatus != "ended" && leaseStatus != "active" {
		return nil, status.Error(codes.InvalidArgument, "status must be active or ended")
	}

	var endDate *time.Time
	if leaseStatus == "ended" {
		now := time.Now()
		endDate = &now
	}

	l, err := s.repo.UpdateStatus(ctx, id, leaseStatus, endDate)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if l == nil {
		return nil, status.Error(codes.NotFound, "lease not found")
	}
	return l, nil
}
