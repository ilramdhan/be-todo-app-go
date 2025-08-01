package model

import "time"

// Todo mendefinisikan struktur data yang sangat kaya untuk sebuah item todo.
// Struct tag `validate` digunakan oleh library validator.
type Todo struct {
	ID          int        `json:"id"`
	UserID      int        `json:"user_id"`
	Title       string     `json:"title" validate:"required,min=3,max=100"`
	Description *string    `json:"description,omitempty"` // Pointer agar bisa NULL dan opsional
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"-"`
}
