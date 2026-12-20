package mocks

import (
	"time"

	"letsgo.rumi/internal/models"
)

var mockUser = models.User{
	ID:       1,
	Name:     "Alice",
	Email:    "alice@example.com",
	Password: []byte("pa$$word"),
	Created:  time.Now(),
}

type UserModel struct{}

func (m *UserModel) Insert(name, email, password string) error {
	if email == mockUser.Email {
		return models.ErrDuplicateEmail
	}
	return nil
}

func (m *UserModel) Get(id int) (models.User, error) {
	if id == mockUser.ID {
		return mockUser, nil
	}
	return models.User{}, nil
}

func (m *UserModel) Authenticate(email, password string) (int, error) {
	if email == mockUser.Email && password == string(mockUser.Password) {
		return mockSnippet.ID, nil
	}
	return 0, models.ErrInvalidCredentials
}

func (m *UserModel) Exists(id int) (bool, error) {
	if id == mockSnippet.ID {
		return true, nil
	}
	return false, nil
}
