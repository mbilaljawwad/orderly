package domain

import "uuid"

type User struct {
	ID       uuid.UUID
	Email    string
	Password string
	Role     string
}

func NewUser(email, password, role string) *User {
	id := uuid.New()
	return &User{
		ID:       id,
		Email:    email,
		Password: password,
		Role:     role,
	}
}
