package transport

import (
	"time"

	"github.com/Racuwcka/service-courier/internal/handlers/response"
)

type StoreRequest struct {
	Name string `validate:"required" json:"name"`
}

type StoreResponse struct {
	response.Response
	CourierID string `json:"courier_id"`
}

type CourierDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type GetResponse struct {
	response.Response
	Courier CourierDTO `json:"courier"`
}
