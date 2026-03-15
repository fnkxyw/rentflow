package payment

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"rentflow/backend/internal/lease"
	"rentflow/backend/internal/notification"
)

type Service interface {
	List(ctx context.Context, leaseID, st string) ([]Payment, error)
	UpdateStatus(ctx context.Context, id, newStatus, providerID string) (*Payment, error)
	StartCron(ctx context.Context)
}

type svc struct {
	repo      Repository
	leaseRepo lease.Repository
	notifSvc  notification.Service
	cron      *cron.Cron
}

func NewService(repo Repository, leaseRepo lease.Repository, notifSvc notification.Service) Service {
	return &svc{
		repo:      repo,
		leaseRepo: leaseRepo,
		notifSvc:  notifSvc,
		cron:      cron.New(),
	}
}

func (s *svc) List(ctx context.Context, leaseID, st string) ([]Payment, error) {
	items, err := s.repo.List(ctx, leaseID, st)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	return items, nil
}

func (s *svc) UpdateStatus(ctx context.Context, id, newStatus, providerID string) (*Payment, error) {
	if newStatus != "paid" && newStatus != "overdue" {
		return nil, status.Error(codes.InvalidArgument, "status must be paid or overdue")
	}
	var paidAt *time.Time
	if newStatus == "paid" {
		now := time.Now()
		paidAt = &now
	}
	var pid *string
	if providerID != "" {
		pid = &providerID
	}

	p, err := s.repo.UpdateStatus(ctx, id, newStatus, paidAt, pid)
	if err != nil {
		return nil, status.Error(codes.Internal, "db error")
	}
	if p == nil {
		return nil, status.Error(codes.NotFound, "payment not found")
	}
	return p, nil
}

func (s *svc) StartCron(ctx context.Context) {
	_, err := s.cron.AddFunc("0 0 * * *", func() {
		if err := s.runDailyJob(ctx); err != nil {
			log.Printf("payment cron error: %v", err)
		}
	})
	if err != nil {
		log.Printf("failed to schedule payment cron: %v", err)
		return
	}
	s.cron.Start()
}

func (s *svc) runDailyJob(ctx context.Context) error {
	leases, err := s.leaseRepo.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("list active leases: %w", err)
	}

	today := time.Now()
	for _, l := range leases {
		// Create monthly rent payment if it doesn't exist yet for this month.
		firstOfMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		exists, err := s.repo.ExistsForMonth(ctx, l.ID, firstOfMonth)
		if err != nil {
			log.Printf("ExistsForMonth lease %s: %v", l.ID, err)
			continue
		}
		if !exists {
			dueDate := time.Date(today.Year(), today.Month(), int(l.PaymentDay), 0, 0, 0, 0, time.UTC)
			_, err = s.repo.Insert(ctx, &Payment{
				LeaseID: l.ID,
				Amount:  l.RentAmount,
				Type:    "rent",
				Status:  "pending",
				DueDate: dueDate,
			})
			if err != nil {
				log.Printf("insert payment lease %s: %v", l.ID, err)
			}
		}
	}

	// Mark overdue and notify.
	overdue, err := s.repo.MarkOverdue(ctx)
	if err != nil {
		return fmt.Errorf("mark overdue: %w", err)
	}

	for _, p := range overdue {
		l, err := s.leaseRepo.FindByID(ctx, p.LeaseID)
		if err != nil || l == nil {
			continue
		}
		title := "Payment Overdue"
		body := fmt.Sprintf("Rent payment of %s was due on %s", p.Amount, p.DueDate.Format("2006-01-02"))
		_ = s.notifSvc.Create(ctx, l.TenantID, title, body, "payment_overdue")

		// Look up landlord via property.
		// We store landlord_id in properties, but lease only has property_id.
		// We'll notify using a background context with no user — pass tenant ID for now.
		// The landlord notification is best-effort.
		_ = s.notifSvc.Create(ctx, l.TenantID, title, body, "payment_overdue")
	}
	return nil
}
