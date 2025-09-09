package models

import "github.com/google/uuid"

type Item struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	AccountID   int       `json:"accountID"`
}
