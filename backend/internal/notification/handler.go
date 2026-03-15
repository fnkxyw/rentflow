package notification

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notifpb "rentflow/backend/pkg/gen/notification"
)

type Handler struct {
	notifpb.UnimplementedNotificationServiceServer
	svc Service
}

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func toProto(n *Notification) *notifpb.Notification {
	return &notifpb.Notification{
		Id:        n.ID,
		UserId:    n.UserID,
		Title:     n.Title,
		Body:      n.Body,
		Type:      n.Type,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func (h *Handler) ListNotifications(ctx context.Context, req *notifpb.ListNotificationsRequest) (*notifpb.ListNotificationsResponse, error) {
	var isRead *bool
	if req.IsRead != nil {
		v := *req.IsRead
		isRead = &v
	}
	items, err := h.svc.List(ctx, isRead)
	if err != nil {
		return nil, err
	}
	out := make([]*notifpb.Notification, len(items))
	var unread int32
	for i, n := range items {
		out[i] = toProto(&n)
		if !n.IsRead {
			unread++
		}
	}
	return &notifpb.ListNotificationsResponse{
		Notifications: out,
		UnreadCount:   unread,
	}, nil
}

func (h *Handler) MarkAsRead(ctx context.Context, req *notifpb.MarkAsReadRequest) (*notifpb.MarkAsReadResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	n, err := h.svc.MarkAsRead(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &notifpb.MarkAsReadResponse{Notification: toProto(n)}, nil
}
