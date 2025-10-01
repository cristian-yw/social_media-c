package models

import "time"

type User struct {
	ID        string    `json:"id"` // UUID
	Email     string    `json:"email"`
	Password  string    `json:"-"` // jangan ditampilkan ke response
	Name      string    `json:"name"`
	Avatar    string    `json:"avatar,omitempty"`
	Bio       string    `json:"bio,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
