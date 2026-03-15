package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	Phone        string    `db:"phone"`
	FullName     string    `db:"full_name"`
	PasswordHash string    `db:"password_hash"`
	Role         string    `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
}

type Repository interface {
	InsertUser(ctx context.Context, u *User) error
	FindUserByEmail(ctx context.Context, email string) (*User, error)
	FindUserByID(ctx context.Context, id string) (*User, error)
}

type repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) Repository { return &repository{pool: pool} }

func (r *repository) InsertUser(ctx context.Context, u *User) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (email, phone, full_name, password_hash, role)
		 VALUES (@email, @phone, @full_name, @password_hash, @role)`,
		pgx.NamedArgs{
			"email":         u.Email,
			"phone":         u.Phone,
			"full_name":     u.FullName,
			"password_hash": u.PasswordHash,
			"role":          u.Role,
		})
	return err
}

func (r *repository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, email, COALESCE(phone,'') AS phone, COALESCE(full_name,'') AS full_name,
		        password_hash, role, created_at
		 FROM users WHERE email = @email`,
		pgx.NamedArgs{"email": email})
	if err != nil {
		return nil, err
	}
	u, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func (r *repository) FindUserByID(ctx context.Context, id string) (*User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, email, COALESCE(phone,'') AS phone, COALESCE(full_name,'') AS full_name,
		        password_hash, role, created_at
		 FROM users WHERE id = @id`,
		pgx.NamedArgs{"id": id})
	if err != nil {
		return nil, err
	}
	u, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}
