package meter

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"rentflow/backend/pkg/middleware"
)

type Service interface {
	Submit(ctx context.Context, req SubmitInput) (*MeterReading, error)
	List(ctx context.Context, leaseID, meterType string) ([]MeterReading, error)
}

type SubmitInput struct {
	LeaseID    string
	Type       string
	Value      float64
	Period     string // YYYY-MM-DD
}

type svc struct{ repo Repository }

func NewService(repo Repository) Service { return &svc{repo: repo} }

func (s *svc) Submit(ctx context.Context, req SubmitInput) (*MeterReading, error) {
	if middleware.RoleFromCtx(ctx) != "tenant" {
		return nil, status.Error(codes.PermissionDenied, "only tenants can submit meter readings")
	}
	if req.LeaseID == "" || req.Type == "" || req.Period == "" {
		return nil, status.Error(codes.InvalidArgument, "lease_id, type, and period are required")
	}

	period, err := time.Parse("2006-01-02", req.Period)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "period must be YYYY-MM-DD")
	}

	exists, err := s.repo.ExistsForPeriod(ctx, req.LeaseID, req.Type, period)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if exists {
		return nil, status.Error(codes.AlreadyExists, "reading already submitted for this period and type")
	}

	userID := middleware.UserIDFromCtx(ctx)
	return s.repo.Insert(ctx, &MeterReading{
		LeaseID:     req.LeaseID,
		Type:        req.Type,
		Value:       req.Value,
		Period:      period,
		SubmittedBy: userID,
	})
}

func (s *svc) List(ctx context.Context, leaseID, meterType string) ([]MeterReading, error) {
	if leaseID == "" {
		return nil, status.Error(codes.InvalidArgument, "lease_id is required")
	}
	items, err := s.repo.List(ctx, leaseID, meterType)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	return items, nil
}
