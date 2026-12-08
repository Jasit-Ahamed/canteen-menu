package domain

import (
	"errors"
	"strings"
)

type User struct {
	ID           int64
	FullName     string
	Email        string
	StudentID    string
	PasswordHash string
	Role         string
}

func (u User) Validate() error {
	if strings.TrimSpace(u.FullName) == "" {
		return errors.New("full name is required")
	}
	if strings.TrimSpace(u.Email) == "" || !strings.Contains(u.Email, "@") {
		return errors.New("valid email is required")
	}
	if strings.TrimSpace(u.StudentID) == "" {
		return errors.New("student ID is required")
	}
	if len(u.PasswordHash) == 0 {
		return errors.New("password is required")
	}
	return nil
}
