package lease

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	leasepb "rentflow/backend/pkg/gen/lease"
)

type Handler struct {
	leasepb.UnimplementedLeaseServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func toProto(l *Lease) *leasepb.Lease {
	pb := &leasepb.Lease{
		Id:         l.ID,
		PropertyId: l.PropertyID,
		TenantId:   l.TenantID,
		RentAmount: l.RentAmount,
		PaymentDay: l.PaymentDay,
		StartDate:  l.StartDate.Format("2006-01-02"),
		Status:     l.Status,
		CreatedAt:  l.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if l.EndDate != nil {
		pb.EndDate = l.EndDate.Format("2006-01-02")
	}
	return pb
}

func (h *Handler) CreateLease(ctx context.Context, req *leasepb.CreateLeaseRequest) (*leasepb.CreateLeaseResponse, error) {
	l, err := h.svc.Create(ctx, CreateInput{
		PropertyID:  req.PropertyId,
		TenantEmail: req.TenantEmail,
		RentAmount:  req.RentAmount,
		PaymentDay:  req.PaymentDay,
		StartDate:   req.StartDate,
	})
	if err != nil {
		return nil, err
	}
	return &leasepb.CreateLeaseResponse{Lease: toProto(l)}, nil
}

func (h *Handler) GetLease(ctx context.Context, req *leasepb.GetLeaseRequest) (*leasepb.GetLeaseResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	l, err := h.svc.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &leasepb.GetLeaseResponse{Lease: toProto(l)}, nil
}

func (h *Handler) ListLeases(ctx context.Context, req *leasepb.ListLeasesRequest) (*leasepb.ListLeasesResponse, error) {
	leases, err := h.svc.List(ctx, req.PropertyId)
	if err != nil {
		return nil, err
	}
	out := make([]*leasepb.Lease, len(leases))
	for i, l := range leases {
		out[i] = toProto(&l)
	}
	return &leasepb.ListLeasesResponse{Leases: out}, nil
}

func (h *Handler) UpdateLeaseStatus(ctx context.Context, req *leasepb.UpdateLeaseStatusRequest) (*leasepb.UpdateLeaseStatusResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	l, err := h.svc.UpdateStatus(ctx, req.Id, req.Status)
	if err != nil {
		return nil, err
	}
	return &leasepb.UpdateLeaseStatusResponse{Lease: toProto(l)}, nil
}
