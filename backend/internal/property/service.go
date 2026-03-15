package property

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/jackc/pgx/v5"

	"rentflow/backend/pkg/middleware"
)

type Service interface {
	Create(ctx context.Context, req CreateInput) (*Property, error)
	Get(ctx context.Context, id string) (*Property, error)
	List(ctx context.Context) ([]Property, error)
	Update(ctx context.Context, req UpdateInput) (*Property, error)
	Delete(ctx context.Context, id string) error
}

type CreateInput struct {
	Title       string
	Address     string
	Area        float64
	Rooms       int32
	Floor       int32
	TotalFloors int32
	Description string
}

type UpdateInput struct {
	ID          string
	Title       string
	Address     string
	Area        float64
	Rooms       int32
	Floor       int32
	TotalFloors int32
	Description string
	Status      string
}

type svc struct{ repo Repository }

func NewService(repo Repository) Service { return &svc{repo: repo} }

func (s *svc) Create(ctx context.Context, req CreateInput) (*Property, error) {
	landlordID := middleware.UserIDFromCtx(ctx)
	if middleware.RoleFromCtx(ctx) != "landlord" {
		return nil, status.Error(codes.PermissionDenied, "only landlords can create properties")
	}
	if req.Title == "" || req.Address == "" {
		return nil, status.Error(codes.InvalidArgument, "title and address are required")
	}
	p := &Property{
		LandlordID:  landlordID,
		Title:       req.Title,
		Address:     req.Address,
		Area:        req.Area,
		Rooms:       req.Rooms,
		Floor:       req.Floor,
		TotalFloors: req.TotalFloors,
		Description: req.Description,
	}
	return s.repo.Insert(ctx, p)
}

func (s *svc) Get(ctx context.Context, id string) (*Property, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if p == nil {
		return nil, status.Error(codes.NotFound, "property not found")
	}
	// tenants can view; landlords can only view own
	if middleware.RoleFromCtx(ctx) == "landlord" && p.LandlordID != middleware.UserIDFromCtx(ctx) {
		return nil, status.Error(codes.PermissionDenied, "access denied")
	}
	return p, nil
}

func (s *svc) List(ctx context.Context) ([]Property, error) {
	landlordID := middleware.UserIDFromCtx(ctx)
	props, err := s.repo.ListByLandlord(ctx, landlordID)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	return props, nil
}

func (s *svc) Update(ctx context.Context, req UpdateInput) (*Property, error) {
	if middleware.RoleFromCtx(ctx) != "landlord" {
		return nil, status.Error(codes.PermissionDenied, "only landlords can update properties")
	}
	landlordID := middleware.UserIDFromCtx(ctx)

	existing, err := s.repo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if existing == nil {
		return nil, status.Error(codes.NotFound, "property not found")
	}
	if existing.LandlordID != landlordID {
		return nil, status.Error(codes.PermissionDenied, "access denied")
	}

	p := &Property{
		ID:          req.ID,
		LandlordID:  landlordID,
		Title:       req.Title,
		Address:     req.Address,
		Area:        req.Area,
		Rooms:       req.Rooms,
		Floor:       req.Floor,
		TotalFloors: req.TotalFloors,
		Description: req.Description,
		Status:      req.Status,
	}
	if p.Status == "" {
		p.Status = existing.Status
	}
	result, err := s.repo.Update(ctx, p)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if result == nil {
		return nil, status.Error(codes.NotFound, "property not found")
	}
	return result, nil
}

func (s *svc) Delete(ctx context.Context, id string) error {
	if middleware.RoleFromCtx(ctx) != "landlord" {
		return status.Error(codes.PermissionDenied, "only landlords can delete properties")
	}
	landlordID := middleware.UserIDFromCtx(ctx)
	err := s.repo.SoftDelete(ctx, id, landlordID)
	if err == pgx.ErrNoRows {
		return status.Error(codes.NotFound, "property not found")
	}
	if err != nil {
		return status.Error(codes.Internal, "db error")
	}
	return nil
}
