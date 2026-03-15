package notification

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Title     string    `db:"title"`
	Body      string    `db:"body"`
	Type      string    `db:"type"`
	IsRead    bool      `db:"is_read"`
	CreatedAt time.Time `db:"created_at"`
}

type Repository interface {
	Insert(ctx context.Context, n *Notification) (*Notification, error)
	ListByUser(ctx context.Context, userID string, isRead *bool) ([]Notification, error)
	MarkRead(ctx context.Context, id, userID string) (*Notification, error)
}

type repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool: pool} }

func (r *repository) Insert(ctx context.Context, n *Notification) (*Notification, error) {
	rows, err := r.pool.Query(ctx,
		`INSERT INTO notifications (user_id, title, body, type)
		 VALUES (@user_id, @title, @body, @type)
		 RETURNING id, user_id, title, COALESCE(body,'') AS body, type, is_read, created_at`,
		pgx.NamedArgs{
			"user_id": n.UserID,
			"title":   n.Title,
			"body":    n.Body,
			"type":    n.Type,
		})
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Notification])
	return &result, err
}

func (r *repository) ListByUser(ctx context.Context, userID string, isRead *bool) ([]Notification, error) {
	q := `SELECT id, user_id, title, COALESCE(body,'') AS body, type, is_read, created_at
	      FROM notifications WHERE user_id = @user_id`
	args := pgx.NamedArgs{"user_id": userID}
	if isRead != nil {
		q += " AND is_read = @is_read"
		args["is_read"] = *isRead
	}
	q += " ORDER BY created_at DESC"
	rows, err := r.pool.Query(ctx, q, args)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Notification])
}

func (r *repository) MarkRead(ctx context.Context, id, userID string) (*Notification, error) {
	rows, err := r.pool.Query(ctx,
		`UPDATE notifications SET is_read=true WHERE id=@id AND user_id=@user_id
		 RETURNING id, user_id, title, COALESCE(body,'') AS body, type, is_read, created_at`,
		pgx.NamedArgs{"id": id, "user_id": userID})
	if err != nil {
		return nil, err
	}
	n, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Notification])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &n, err
}
