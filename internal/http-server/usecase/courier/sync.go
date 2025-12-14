package courier

import (
	"context"
)

type Provider interface {
	SyncOrder(ctx context.Context, orderId string) error
	UpdateStatus(ctx context.Context, orderId string, status string) error
}

type Service struct {
	provider Provider
}

func New(p Provider) *Service {
	return &Service{
		provider: p,
	}
}

func (s Service) SyncOrder(ctx context.Context, OrderId string) error {
	//orderUUID, err := uuid.Parse(event.OrderId)
	//if err != nil {
	//	return err
	//}

	if err := s.provider.SyncOrder(ctx, OrderId); err != nil {
		return err
	}

	return nil
}

func (s Service) UpdateStatus(ctx context.Context, orderId string, status string) error {
	//orderUUID, err := uuid.Parse(event.OrderId)
	//if err != nil {
	//	return err
	//}

	if err := s.provider.UpdateStatus(ctx, orderId, status); err != nil {
		return err
	}

	return nil
}
