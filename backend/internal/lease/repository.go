package lease

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Lease struct {
	ID         string     `db:"id"`
	PropertyID string     `db:"property_id"`
	TenantID   string     `db:"tenant_id"`
	RentAmount string     `db:"rent_amount"` // decimal::text
	PaymentDay int32      `db:"payment_day"`
	StartDate  time.Time  `db:"start_date"`
	EndDate    *time.Time `db:"end_date"` // nullable
	Status     string     `db:"status"`
	CreatedAt  time.Time  `db:"created_at"`
}

type Repository interface {
	Insert(ctx context.Context, l *Lease) (*Lease, error)
	FindByID(ctx context.Context, id string) (*Lease, error)
	ListByLandlord(ctx context.Context, landlordID string, propertyID string) ([]Lease, error)
	ListByTenant(ctx context.Context, tenantID string) ([]Lease, error)
	ListActive(ctx context.Context) ([]Lease, error)
	UpdateStatus(ctx context.Context, id, status string, endDate *time.Time) (*Lease, error)
}

type repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool: pool} }

const leaseSelect = `SELECT l.id, l.property_id, l.tenant_id,
	l.rent_amount::text AS rent_amount, l.payment_day,
	l.start_date, l.end_date, l.status, l.created_at`

func (r *repository) Insert(ctx context.Context, l *Lease) (*Lease, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO leases (property_id, tenant_id, rent_amount, payment_day, start_date, status)
		 VALUES (@property_id, @tenant_id, @rent_amount, @payment_day, @start_date, 'active')
		 RETURNING id, property_id, tenant_id, rent_amount::text AS rent_amount,
		           payment_day, start_date, end_date, status, created_at`,
		pgx.NamedArgs{
			"property_id":  l.PropertyID,
			"tenant_id":    l.TenantID,
			"rent_amount":  l.RentAmount,
			"payment_day":  l.PaymentDay,
			"start_date":   l.StartDate,
		})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Lease])
	return &result, err
}

func (r *repository) FindByID(ctx context.Context, id string) (*Lease, error) {
	rows, err := r.pool.Query(ctx,
		leaseSelect+` FROM leases l WHERE l.id = @id`,
		pgx.NamedArgs{"id": id})
	if err != nil {
		return nil, err
	}
	l, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Lease])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &l, err
}

func (r *repository) ListByLandlord(ctx context.Context, landlordID, propertyID string) ([]Lease, error) {
	q := leaseSelect + ` FROM leases l
		 JOIN properties p ON p.id = l.property_id
		 WHERE p.landlord_id = @landlord_id`
	args := pgx.NamedArgs{"landlord_id": landlordID}
	if propertyID != "" {
		q += " AND l.property_id = @property_id"
		args["property_id"] = propertyID
	}
	q += " ORDER BY l.created_at DESC"
	rows, err := r.pool.Query(ctx, q, args)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Lease])
}

func (r *repository) ListByTenant(ctx context.Context, tenantID string) ([]Lease, error) {
	rows, err := r.pool.Query(ctx,
		leaseSelect+` FROM leases l WHERE l.tenant_id = @tenant_id ORDER BY l.created_at DESC`,
		pgx.NamedArgs{"tenant_id": tenantID})
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Lease])
}

func (r *repository) ListActive(ctx context.Context) ([]Lease, error) {
	rows, err := r.pool.Query(ctx,
		leaseSelect+` FROM leases l WHERE l.status = 'active'`,
		pgx.NamedArgs{})
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Lease])
}

func (r *repository) UpdateStatus(ctx context.Context, id, newStatus string, endDate *time.Time) (*Lease, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE leases SET status=@status, end_date=@end_date WHERE id=@id
		 RETURNING id, property_id, tenant_id, rent_amount::text AS rent_amount,
		           payment_day, start_date, end_date, status, created_at`,
		pgx.NamedArgs{"id": id, "status": newStatus, "end_date": endDate})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Lease])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &result, err
}
