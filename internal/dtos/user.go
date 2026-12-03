package dtos

type User struct {
	ID            int64  `json:"id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
	AccountLocked bool   `json:"account_locked"`
	AvatarURL     string `json:"avatar_url"`
	CreatedAt     string `json:"created_at"`
}
