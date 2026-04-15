package models

import (
	pb "agrodrone/api/gen/users"
	"time"
)

type User struct {
	ID              uint64
	Email           string
	Phone           string
	FirstName       string
	LastName        string
	Surname         string
	Role            pb.UserRole
	PasswordHash    string
	IsEmailVerified bool
	CreatedAt       time.Time
}

type UserRefreshData struct {
	User      *User
	ExpiresAt time.Time
}
