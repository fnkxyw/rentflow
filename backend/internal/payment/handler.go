package payment

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	paymentpb "rentflow/backend/pkg/gen/payment"
)

type Handler struct {
	paymentpb.UnimplementedPaymentServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func toProto(p *Payment) *paymentpb.Payment {
	pb := &paymentpb.Payment{
		Id:        p.ID,
		LeaseId:   p.LeaseID,
		Amount:    p.Amount,
		Type:      p.Type,
		Status:    p.Status,
		DueDate:   p.DueDate.Format("2006-01-02"),
		CreatedAt: p.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if p.PaidAt != nil {
		pb.PaidAt = p.PaidAt.Format("2006-01-02T15:04:05Z")
	}
	if p.ProviderID != nil {
		pb.ProviderId = *p.ProviderID
	}
	return pb
}

func (h *Handler) ListPayments(ctx context.Context, req *paymentpb.ListPaymentsRequest) (*paymentpb.ListPaymentsResponse, error) {
	items, err := h.svc.List(ctx, req.LeaseId, req.Status)
	if err != nil {
		return nil, err
	}
	out := make([]*paymentpb.Payment, len(items))
	for i, p := range items {
		out[i] = toProto(&p)
	}
	return &paymentpb.ListPaymentsResponse{Payments: out}, nil
}

func (h *Handler) UpdatePaymentStatus(ctx context.Context, req *paymentpb.UpdatePaymentStatusRequest) (*paymentpb.UpdatePaymentStatusResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	p, err := h.svc.UpdateStatus(ctx, req.Id, req.Status, req.ProviderId)
	if err != nil {
		return nil, err
	}
	return &paymentpb.UpdatePaymentStatusResponse{Payment: toProto(p)}, nil
}
