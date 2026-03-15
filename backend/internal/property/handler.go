package property

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	propertypb "rentflow/backend/pkg/gen/property"
)

type Handler struct {
	propertypb.UnimplementedPropertyServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func toProto(p *Property) *propertypb.Property {
	return &propertypb.Property{
		Id:          p.ID,
		LandlordId:  p.LandlordID,
		Title:       p.Title,
		Address:     p.Address,
		Area:        p.Area,
		Rooms:       p.Rooms,
		Floor:       p.Floor,
		TotalFloors: p.TotalFloors,
		Description: p.Description,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func (h *Handler) CreateProperty(ctx context.Context, req *propertypb.CreatePropertyRequest) (*propertypb.CreatePropertyResponse, error) {
	p, err := h.svc.Create(ctx, CreateInput{
		Title:       req.Title,
		Address:     req.Address,
		Area:        req.Area,
		Rooms:       req.Rooms,
		Floor:       req.Floor,
		TotalFloors: req.TotalFloors,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}
	return &propertypb.CreatePropertyResponse{Property: toProto(p)}, nil
}

func (h *Handler) GetProperty(ctx context.Context, req *propertypb.GetPropertyRequest) (*propertypb.GetPropertyResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	p, err := h.svc.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &propertypb.GetPropertyResponse{Property: toProto(p)}, nil
}

func (h *Handler) ListProperties(ctx context.Context, _ *propertypb.ListPropertiesRequest) (*propertypb.ListPropertiesResponse, error) {
	props, err := h.svc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*propertypb.Property, len(props))
	for i, p := range props {
		out[i] = toProto(&p)
	}
	return &propertypb.ListPropertiesResponse{Properties: out}, nil
}

func (h *Handler) UpdateProperty(ctx context.Context, req *propertypb.UpdatePropertyRequest) (*propertypb.UpdatePropertyResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	p, err := h.svc.Update(ctx, UpdateInput{
		ID:          req.Id,
		Title:       req.Title,
		Address:     req.Address,
		Area:        req.Area,
		Rooms:       req.Rooms,
		Floor:       req.Floor,
		TotalFloors: req.TotalFloors,
		Description: req.Description,
		Status:      req.Status,
	})
	if err != nil {
		return nil, err
	}
	return &propertypb.UpdatePropertyResponse{Property: toProto(p)}, nil
}

func (h *Handler) DeleteProperty(ctx context.Context, req *propertypb.DeletePropertyRequest) (*propertypb.DeletePropertyResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	if err := h.svc.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	return &propertypb.DeletePropertyResponse{}, nil
}
