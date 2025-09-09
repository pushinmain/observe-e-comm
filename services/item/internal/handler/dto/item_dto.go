package dto

import "github.com/pushinmain/observe-e-comm/services/item/internal/domain/models"

type UpdateItemRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	AccountId   int     `json:"account_id"`
}

type UpdateItemResponse struct {
	Message string       `json:"message"`
	Item    *models.Item `json:"item"`
}
