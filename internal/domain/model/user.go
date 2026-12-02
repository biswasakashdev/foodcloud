package model

import accountsTypesv1 "github.com/biswasakashdev/swiftmart/gen/go/types/accounts/v1"

type UserID string

type User struct {
	ID             UserID
	Email          string
	FirstName      string
	LastName       string
	HashedPassword string
	CreatedAt      string
	AccountLocked  bool
	Avatar         string
}

func (id UserID) String() string {
	return string(id)
}

func (user *User) ToUserProto() *accountsTypesv1.UsersProto {
	return &accountsTypesv1.UsersProto{
		Id:             string(user.ID),
		Email:          user.Email,
		FirstName:      user.FirstName,
		LastName:       user.LastName,
		CreatedAt:      user.CreatedAt,
		AccountEnabled: user.AccountLocked,
		Avatar:         &user.Avatar,
	}
}
