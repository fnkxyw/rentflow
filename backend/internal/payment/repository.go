package payment

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Payment struct {
	ID         string     `db:"id"`
	LeaseID    string     `db:"lease_id"`
	Amount     string     `db:"amount"` // decimal::text
	Type       string     `db:"type"`
	Status     string     `db:"status"`
	DueDate    time.Time  `db:"due_date"`
	PaidAt     *time.Time `db:"paid_at"`
	ProviderID *string    `db:"provider_id"`
	CreatedAt  time.Time  `db:"created_at"`
}

type Repository interface {
	Insert(ctx context.Context, p *Payment) (*Payment, error)
	FindByID(ctx context.Context, id string) (*Payment, error)
	List(ctx context.Context, leaseID, status string) ([]Payment, error)
	// ExistsForMonth checks if a rent payment already exists for a lease+month combo.
	ExistsForMonth(ctx context.Context, leaseID string, month time.Time) (bool, error)
	UpdateStatus(ctx context.Context, id, newStatus string, paidAt *time.Time, providerID *string) (*Payment, error)
	// MarkOverdue marks all pending payments with due_date < today as overdue and returns them.
	MarkOverdue(ctx context.Context) ([]Payment, error)
}

type repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool: pool} }

const paySelect = `SELECT id, lease_id, amount::text AS amount, type, status,
	due_date, paid_at, provider_id, created_at`

func (r *repository) Insert(ctx context.Context, p *Payment) (*Payment, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO payments (lease_id, amount, type, status, due_date)
		 VALUES (@lease_id, @amount, @type, @status, @due_date)
		 RETURNING id, lease_id, amount::text AS amount, type, status,
		           due_date, paid_at, provider_id, created_at`,
		pgx.NamedArgs{
			"lease_id": p.LeaseID,
			"amount":   p.Amount,
			"type":     p.Type,
			"status":   p.Status,
			"due_date": p.DueDate,
		})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Payment])
	return &result, err
}

func (r *repository) FindByID(ctx context.Context, id string) (*Payment, error) {
	rows, err := r.pool.Query(ctx,
		paySelect+` FROM payments WHERE id = @id`,
		pgx.NamedArgs{"id": id})
	if err != nil {
		return nil, err
	}
	p, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Payment])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (r *repository) List(ctx context.Context, leaseID, st string) ([]Payment, error) {
	q := paySelect + " FROM payments WHERE 1=1"
	args := pgx.NamedArgs{}
	if leaseID != "" {
		q += " AND lease_id = @lease_id"
		args["lease_id"] = leaseID
	}
	if st != "" {
		q += " AND status = @status"
		args["status"] = st
	}
	q += " ORDER BY due_date DESC"
	rows, err := r.pool.Query(ctx, q, args)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Payment])
}

func (r *repository) ExistsForMonth(ctx context.Context, leaseID string, month time.Time) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM payments
		 WHERE lease_id = @lease_id AND type = 'rent'
		   AND DATE_TRUNC('month', due_date) = DATE_TRUNC('month', @month::date)`,
		pgx.NamedArgs{"lease_id": leaseID, "month": month}).Scan(&count)
	return count > 0, err
}

func (r *repository) UpdateStatus(ctx context.Context, id, newStatus string, paidAt *time.Time, providerID *string) (*Payment, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE payments SET status=@status, paid_at=@paid_at, provider_id=@provider_id
		 WHERE id=@id
		 RETURNING id, lease_id, amount::text AS amount, type, status,
		           due_date, paid_at, provider_id, created_at`,
		pgx.NamedArgs{
			"id":          id,
			"status":      newStatus,
			"paid_at":     paidAt,
			"provider_id": providerID,
		})
	if err != nil {
		return nil, err
	}
	p, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Payment])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (r *repository) MarkOverdue(ctx context.Context) ([]Payment, error) {
	rows, err := r.pool.Query(ctx,
		paySelect+` FROM payments
		 WHERE status = 'pending' AND due_date < CURRENT_DATE
		 FOR UPDATE SKIP LOCKED`,
		pgx.NamedArgs{})
	if err != nil {
		return nil, err
	}
	pending, err := pgx.CollectRows(rows, pgx.RowToStructByName[Payment])
	if err != nil || len(pending) == 0 {
		return pending, err
	}

	ids := make([]string, len(pending))
	for i, p := range pending {
		ids[i] = p.ID
	}
	_, err = r.pool.Exec(ctx,
		`UPDATE payments SET status='overdue' WHERE id = ANY(@ids)`,
		pgx.NamedArgs{"ids": ids})
	return pending, err
}
