package handler

import (
	"errors"
	// "fmt"
)

type UserSignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (u UserSignUp) Validate() error {
	if u.Name == "" || u.Email == "" || u.Password == "" {
		return errors.New("name, email, and password are required")
	}

	return nil
}