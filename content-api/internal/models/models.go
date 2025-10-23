package models

import "time"

type User struct {
	ID       int     `json:"id" db:"id"`
	Username string  `json:"username" db:"username"`
	Income   float64 `json:"income" db:"income"`
}

type Transaction struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id"  db:"user_id"`
	Amount    float64   `json:"amount" db:"amount"`
	Category  string    `json:"category" db:"category"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Goal struct {
	ID            int        `json:"id" db:"id"`
	UserID        int        `json:"user_id" db:"user_id"`
	Title         string     `json:"title" db:"title"`
	Target        float64    `json:"target" db:"target"`
	CurrentAmount float64    `json:"current_amount" db:"current_amount"`
	DueDate       *time.Time `json:"due_date" db:"due_date"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}
