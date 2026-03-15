package meter

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	meterpb "rentflow/backend/pkg/gen/meter"
)

type Handler struct {
	meterpb.UnimplementedMeterServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func toProto(m *MeterReading) *meterpb.MeterReading {
	return &meterpb.MeterReading{
		Id:          m.ID,
		LeaseId:     m.LeaseID,
		Type:        m.Type,
		Value:       m.Value,
		Period:      m.Period.Format("2006-01-02"),
		SubmittedBy: m.SubmittedBy,
		CreatedAt:   m.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func (h *Handler) SubmitReading(ctx context.Context, req *meterpb.SubmitReadingRequest) (*meterpb.SubmitReadingResponse, error) {
	m, err := h.svc.Submit(ctx, SubmitInput{
		LeaseID: req.LeaseId,
		Type:    req.Type,
		Value:   req.Value,
		Period:  req.Period,
	})
	if err != nil {
		return nil, err
	}
	return &meterpb.SubmitReadingResponse{Reading: toProto(m)}, nil
}

func (h *Handler) ListReadings(ctx context.Context, req *meterpb.ListReadingsRequest) (*meterpb.ListReadingsResponse, error) {
	if req.LeaseId == "" {
		return nil, status.Error(codes.InvalidArgument, "lease_id is required")
	}
	items, err := h.svc.List(ctx, req.LeaseId, req.Type)
	if err != nil {
		return nil, err
	}
	out := make([]*meterpb.MeterReading, len(items))
	for i, m := range items {
		out[i] = toProto(&m)
	}
	return &meterpb.ListReadingsResponse{Readings: out}, nil
}
