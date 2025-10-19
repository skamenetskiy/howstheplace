package entity

import "time"

type Account struct {
	ID          int64     `db:"id"`
	Email       string    `db:"email"`
	DisplayName string    `db:"display_name"`
	CreatedAt   time.Time `db:"created_at"`
	IsAdmin     bool      `db:"is_admin"`
	IsModerator bool      `db:"is_moderator"`
}
