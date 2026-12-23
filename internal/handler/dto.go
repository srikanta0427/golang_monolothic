package handler

import (
	"errors"
	"strings"
)

type CreateListing struct {
	// Id string	`json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	City        string  `json:"city"`
}

func (cl CreateListing) Validate() error {
	if strings.TrimSpace(cl.Title) == "" {
		return errors.New("title is required")
	}
	if strings.TrimSpace(cl.Description) == "" {
		return errors.New("description is required")
	}
	if cl.Price <= 0 {
		return errors.New("price must be a positive number")
	}
	if strings.TrimSpace(cl.City) == "" {
		return errors.New("city is required")
	}
	return nil
}
