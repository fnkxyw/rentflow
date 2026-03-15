package notification

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"rentflow/backend/pkg/middleware"
)

type Service interface {
	List(ctx context.Context, isRead *bool) ([]Notification, error)
	MarkAsRead(ctx context.Context, id string) (*Notification, error)
	Create(ctx context.Context, userID, title, body, notifType string) error
}

type svc struct{ repo Repository }

func NewService(repo Repository) Service { return &svc{repo: repo} }

func (s *svc) List(ctx context.Context, isRead *bool) ([]Notification, error) {
	userID := middleware.UserIDFromCtx(ctx)
	items, err := s.repo.ListByUser(ctx, userID, isRead)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	return items, nil
}

func (s *svc) MarkAsRead(ctx context.Context, id string) (*Notification, error) {
	userID := middleware.UserIDFromCtx(ctx)
	n, err := s.repo.MarkRead(ctx, id, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if n == nil {
		return nil, status.Error(codes.NotFound, "notification not found")
	}
	return n, nil
}

// Create is used internally (e.g. by the payment cron job).
func (s *svc) Create(ctx context.Context, userID, title, body, notifType string) error {
	_, err := s.repo.Insert(ctx, &Notification{
		UserID: userID,
		Title:  title,
		Body:   body,
		Type:   notifType,
	})
	return err
}
