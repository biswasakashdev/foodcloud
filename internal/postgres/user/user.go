package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/biswasakashdev/foodcloud/internal/domain/model"
	"github.com/biswasakashdev/foodcloud/internal/domain/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	db *pgxpool.Pool
}

func NewPostgresUserRepository(db *pgxpool.Pool) repository.UserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) CreateUser(ctx context.Context, userModel *model.User) (*model.User, error) {
	userID := uuid.New().String()

	query := `
		INSERT INTO users (id, first_name, last_name, email, hashed_password, created_at, updated_at, account_locked, avatar)
		VALUES ($1, $2, $3, LOWER($4), $5, NOW(), NOW(), $6, $7)
		RETURNING id, first_name, last_name, email, hashed_password, created_at, updated_at, account_locked, avatar
	`

	var u user
	err := r.db.QueryRow(ctx, query, userID, userModel.FirstName, userModel.LastName, userModel.Email, userModel.HashedPassword, userModel.AccountLocked, userModel.Avatar).Scan(
		&u.id,
		&u.firstName,
		&u.lastName,
		&u.email,
		&u.hashedPassword,
		&u.createdAt,
		&u.updatedAt,
		&u.accountLocked,
		&u.avatar,
	)

	if err != nil {
		return nil, err
	}

	return r.toModel(&u), nil
}

func (r *PostgresUserRepository) FindUserByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT id, first_name, last_name, email, hashed_password, created_at, updated_at, account_locked, avatar
		FROM users
		WHERE email = LOWER($1)
	`

	var u user
	err := r.db.QueryRow(ctx, query, email).Scan(
		&u.id,
		&u.firstName,
		&u.lastName,
		&u.email,
		&u.hashedPassword,
		&u.createdAt,
		&u.updatedAt,
		&u.accountLocked,
		&u.avatar,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrUserNotFound
		}
		return nil, err
	}

	return r.toModel(&u), nil
}

func (r *PostgresUserRepository) FindUserByID(ctx context.Context, userID model.UserID) (*model.User, error) {
	query := `
		SELECT id, first_name, last_name, email, hashed_password, created_at, updated_at, account_locked, avatar
		FROM users
		WHERE id = $1
	`

	var u user
	err := r.db.QueryRow(ctx, query, string(userID)).Scan(
		&u.id,
		&u.firstName,
		&u.lastName,
		&u.email,
		&u.hashedPassword,
		&u.createdAt,
		&u.updatedAt,
		&u.accountLocked,
		&u.avatar,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrUserNotFound
		}
		return nil, err
	}

	return r.toModel(&u), nil
}

func (r *PostgresUserRepository) toModel(u *user) *model.User {
	return &model.User{
		ID:             model.UserID(u.id),
		Email:          u.email,
		FirstName:      u.firstName,
		LastName:       u.lastName,
		AccountLocked:  u.accountLocked,
		Avatar:         u.avatar,
		HashedPassword: u.hashedPassword,
		CreatedAt:      u.createdAt.String(),
	}
}

func (r *PostgresUserRepository) IsEmailExist(ctx context.Context, email string) (bool, error) {
	query := `
		SELECT EXISTS(SELECT 1 FROM users WHERE email = LOWER($1))
	`

	var exists bool
	err := r.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}
