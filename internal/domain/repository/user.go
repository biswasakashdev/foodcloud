package repository

import (
	"context"
	"errors"

	accountsmodl "github.com/biswasakashdev/foodcloud/internal/domain/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	CreateUser(ctx context.Context, userModel *accountsmodl.User) (*accountsmodl.User, error)

	FindUserByEmail(ctx context.Context, email string) (*accountsmodl.User, error)

	FindUserByID(ctx context.Context, userID accountsmodl.UserID) (*accountsmodl.User, error)

	IsEmailExist(ctx context.Context, email string) (bool, error)
}
