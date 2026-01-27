package order

import (
	"context"
	"errors"
	"testing"
)

const testOrderID string = "123e4567-e89b-12d3-a456-426614174000"

type mockFetcher struct {
	fetchByIDFunc func(ctx context.Context, orderID string) (*Response, error)
}

func (m *mockFetcher) FetchByID(ctx context.Context, orderID string) (*Response, error) {
	if m.fetchByIDFunc != nil {
		return m.fetchByIDFunc(ctx, orderID)
	}
	return nil, errors.New("not implemented")
}

func TestValidator_ValidateOrder_Success(t *testing.T) {
	orderID := testOrderID

	mock := &mockFetcher{
		fetchByIDFunc: func(ctx context.Context, id string) (*Response, error) {
			if id != orderID {
				t.Errorf("FetchByID called with wrong ID: got %s, want %s", id, orderID)
			}
			return &Response{
				ID:     orderID,
				Status: "created",
			}, nil
		},
	}

	validator := NewValidator(mock)
	ctx := context.Background()

	err := validator.ValidateOrder(ctx, orderID)
	if err != nil {
		t.Fatalf("ValidateOrder() error = %v, want nil", err)
	}
}

func TestValidator_ValidateOrder_IDMismatch(t *testing.T) {
	orderID := testOrderID
	wrongID := "wrong-id"

	mock := &mockFetcher{
		fetchByIDFunc: func(ctx context.Context, id string) (*Response, error) {
			return &Response{
				ID:     wrongID,
				Status: "created",
			}, nil
		},
	}

	validator := NewValidator(mock)
	ctx := context.Background()

	err := validator.ValidateOrder(ctx, orderID)
	if err == nil {
		t.Fatal("ValidateOrder() error = nil, want error")
	}

	expectedError := "order ID mismatch"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("ValidateOrder() error = %v, want error containing '%s'", err, expectedError)
	}
}

func TestValidator_ValidateOrder_FetcherError(t *testing.T) {
	orderID := testOrderID
	fetcherError := errors.New("network error")

	mock := &mockFetcher{
		fetchByIDFunc: func(ctx context.Context, id string) (*Response, error) {
			return nil, fetcherError
		},
	}

	validator := NewValidator(mock)
	ctx := context.Background()

	err := validator.ValidateOrder(ctx, orderID)
	if err == nil {
		t.Fatal("ValidateOrder() error = nil, want error")
	}

	if !errors.Is(err, fetcherError) && err.Error()[:len("failed to fetch order")] != "failed to fetch order" {
		t.Errorf("ValidateOrder() error = %v, want error containing 'failed to fetch order'", err)
	}
}
