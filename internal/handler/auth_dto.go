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

// for signin 

type UserSignin struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

func (u UserSignin) Validate() error {
	if u.Email == "" || u.Password == ""{
		return errors.New("input invalid")
	}
	return nil
}


type SinginResponse struct {
	Token string `json:"token"`
	ExpiresAt int64 `json:"expires_at"`
}