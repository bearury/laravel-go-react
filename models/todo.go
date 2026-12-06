package models

import (
	"time"
)

type Todo struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Complete   bool       `json:"complete"`
	CompleteAt *time.Time `json:"complete_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
