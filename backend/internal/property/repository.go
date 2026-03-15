package property

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Property struct {
	ID          string    `db:"id"`
	LandlordID  string    `db:"landlord_id"`
	Title       string    `db:"title"`
	Address     string    `db:"address"`
	Area        float64   `db:"area"`
	Rooms       int32     `db:"rooms"`
	Floor       int32     `db:"floor"`
	TotalFloors int32     `db:"total_floors"`
	Description string    `db:"description"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
}

type Repository interface {
	Insert(ctx context.Context, p *Property) (*Property, error)
	FindByID(ctx context.Context, id string) (*Property, error)
	ListByLandlord(ctx context.Context, landlordID string) ([]Property, error)
	Update(ctx context.Context, p *Property) (*Property, error)
	SoftDelete(ctx context.Context, id, landlordID string) error
}

type repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool: pool} }

func (r *repository) Insert(ctx context.Context, p *Property) (*Property, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO properties (landlord_id, title, address, area, rooms, floor, total_floors, description)
		 VALUES (@landlord_id, @title, @address, @area, @rooms, @floor, @total_floors, @description)
		 RETURNING id, landlord_id, title, address, COALESCE(area,0) AS area,
		           COALESCE(rooms,0) AS rooms, COALESCE(floor,0) AS floor,
		           COALESCE(total_floors,0) AS total_floors, COALESCE(description,'') AS description,
		           status, created_at`,
		pgx.NamedArgs{
			"landlord_id":  p.LandlordID,
			"title":        p.Title,
			"address":      p.Address,
			"area":         p.Area,
			"rooms":        p.Rooms,
			"floor":        p.Floor,
			"total_floors": p.TotalFloors,
			"description":  p.Description,
		})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Property])
	return &result, err
}

func (r *repository) FindByID(ctx context.Context, id string) (*Property, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, landlord_id, title, address, COALESCE(area,0) AS area,
		        COALESCE(rooms,0) AS rooms, COALESCE(floor,0) AS floor,
		        COALESCE(total_floors,0) AS total_floors, COALESCE(description,'') AS description,
		        status, created_at
		 FROM properties WHERE id = @id`,
		pgx.NamedArgs{"id": id})
	if err != nil {
		return nil, err
	}
	p, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Property])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (r *repository) ListByLandlord(ctx context.Context, landlordID string) ([]Property, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, landlord_id, title, address, COALESCE(area,0) AS area,
		        COALESCE(rooms,0) AS rooms, COALESCE(floor,0) AS floor,
		        COALESCE(total_floors,0) AS total_floors, COALESCE(description,'') AS description,
		        status, created_at
		 FROM properties WHERE landlord_id = @landlord_id ORDER BY created_at DESC`,
		pgx.NamedArgs{"landlord_id": landlordID})
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Property])
}

func (r *repository) Update(ctx context.Context, p *Property) (*Property, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE properties
		 SET title=@title, address=@address, area=@area, rooms=@rooms, floor=@floor,
		     total_floors=@total_floors, description=@description, status=@status
		 WHERE id=@id AND landlord_id=@landlord_id
		 RETURNING id, landlord_id, title, address, COALESCE(area,0) AS area,
		           COALESCE(rooms,0) AS rooms, COALESCE(floor,0) AS floor,
		           COALESCE(total_floors,0) AS total_floors, COALESCE(description,'') AS description,
		           status, created_at`,
		pgx.NamedArgs{
			"id":           p.ID,
			"landlord_id":  p.LandlordID,
			"title":        p.Title,
			"address":      p.Address,
			"area":         p.Area,
			"rooms":        p.Rooms,
			"floor":        p.Floor,
			"total_floors": p.TotalFloors,
			"description":  p.Description,
			"status":       p.Status,
		})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Property])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &result, err
}

func (r *repository) SoftDelete(ctx context.Context, id, landlordID string) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE properties SET status='inactive' WHERE id=@id AND landlord_id=@landlord_id`,
		pgx.NamedArgs{"id": id, "landlord_id": landlordID})
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
