package courier

import (
	"context"
	"log"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
	"github.com/Racuwcka/service-courier/internal/handlers/worker/order"
)

type Provider interface {
	SyncOrder(ctx context.Context, orderId string) error
	UpdateStatus(ctx context.Context, orderId string, status string) error
}

type Processor struct {
	provider Provider
}

func New(p Provider) *Processor {
	return &Processor{
		provider: p,
	}
}

func (p *Processor) ProcessOrderStatusChanged(ctx context.Context, event order.StatusChanged) error {
	if event.Status == entity.OrderStatusCreated {
		log.Printf("creating order, id: %s", event.OrderID)
		return p.provider.SyncOrder(ctx, event.OrderID)
	}
	return p.provider.UpdateStatus(ctx, event.OrderID, string(event.Status))
}
