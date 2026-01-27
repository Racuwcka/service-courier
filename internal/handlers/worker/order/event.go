package order

import (
	"time"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
)

type StatusChanged struct {
	OrderID   string             `json:"order_id"`
	Status    entity.OrderStatus `json:"status"`
	CreatedAt time.Time          `json:"created_at"`
}
