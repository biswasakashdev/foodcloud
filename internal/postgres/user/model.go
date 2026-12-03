package user

import "time"

type user struct {
	id             string    `db:"id"`
	firstName      string    `db:"first_name"`
	lastName       string    `db:"last_name"`
	email          string    `db:"email"`
	hashedPassword string    `db:"hashed_password"`
	accountLocked  bool      `db:"account_locked"`
	avatarURL      string    `db:"avatar_url"`
	createdAt      time.Time `db:"created_at"`
}
