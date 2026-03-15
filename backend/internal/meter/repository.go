package meter

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MeterReading struct {
	ID          string    `db:"id"`
	LeaseID     string    `db:"lease_id"`
	Type        string    `db:"type"`
	Value       float64   `db:"value"`
	Period      time.Time `db:"period"`
	SubmittedBy string    `db:"submitted_by"`
	CreatedAt   time.Time `db:"created_at"`
}

type Repository interface {
	Insert(ctx context.Context, m *MeterReading) (*MeterReading, error)
	ExistsForPeriod(ctx context.Context, leaseID, meterType string, period time.Time) (bool, error)
	List(ctx context.Context, leaseID, meterType string) ([]MeterReading, error)
}

type repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool: pool} }

func (r *repository) Insert(ctx context.Context, m *MeterReading) (*MeterReading, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO meter_readings (lease_id, type, value, period, submitted_by)
		 VALUES (@lease_id, @type, @value, @period, @submitted_by)
		 RETURNING id, lease_id, type, value, period, submitted_by, created_at`,
		pgx.NamedArgs{
			"lease_id":     m.LeaseID,
			"type":         m.Type,
			"value":        m.Value,
			"period":       m.Period,
			"submitted_by": m.SubmittedBy,
		})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[MeterReading])
	return &result, err
}

func (r *repository) ExistsForPeriod(ctx context.Context, leaseID, meterType string, period time.Time) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM meter_readings
		 WHERE lease_id=@lease_id AND type=@type
		   AND DATE_TRUNC('month', period)=DATE_TRUNC('month', @period::date)`,
		pgx.NamedArgs{"lease_id": leaseID, "type": meterType, "period": period}).Scan(&count)
	return count > 0, err
}

func (r *repository) List(ctx context.Context, leaseID, meterType string) ([]MeterReading, error) {
	q := `SELECT id, lease_id, type, value, period, submitted_by, created_at
	      FROM meter_readings WHERE lease_id = @lease_id`
	args := pgx.NamedArgs{"lease_id": leaseID}
	if meterType != "" {
		q += " AND type = @type"
		args["type"] = meterType
	}
	q += " ORDER BY period DESC"
	rows, err := r.pool.Query(ctx, q, args)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[MeterReading])
}
