package user

import "time"

type user struct {
	id             string    `db:"id"`
	firstName      string    `db:"first_name"`
	lastName       string    `db:"last_name"`
	email          string    `db:"email"`
	hashedPassword string    `db:"hashed_password"`
	createdAt      time.Time `db:"created_at"`
	updatedAt      time.Time `db:"updated_at"`
	accountLocked  bool      `db:"account_locked"`
	avatar         string    `db:"avatar"`
}
