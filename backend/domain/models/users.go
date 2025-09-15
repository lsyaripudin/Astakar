package models

import "time"

type Users struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Email     string    `json:"email"`
	RoleID    string    `json:"role_id"` // 'System Administrator' or 'Employee'
	CreatedAt time.Time `json:"created_at"`
}
