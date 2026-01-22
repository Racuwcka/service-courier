package order

import (
	"context"
	"fmt"
)

type Response struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type Fetcher interface {
	FetchByID(ctx context.Context, orderID string) (*Response, error)
}

type Validator struct {
	fetcher Fetcher
}

func NewValidator(fetcher Fetcher) *Validator {
	return &Validator{
		fetcher: fetcher,
	}
}

func (v *Validator) ValidateOrder(ctx context.Context, orderID string) error {
	orderResponse, err := v.fetcher.FetchByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to fetch order: %w", err)
	}

	if orderResponse.ID != orderID {
		return fmt.Errorf("order ID mismatch: expected %s, got %s", orderID, orderResponse.ID)
	}

	return nil
}
