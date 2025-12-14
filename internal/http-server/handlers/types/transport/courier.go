package transport

import "github.com/Racuwcka/service-courier/internal/lib/api/response"

type StoreRequest struct {
	Name string `validate:"required" json:"name"`
}

type StoreResponse struct {
	response.Response
	CourierId string `json:"courier_id"`
}
