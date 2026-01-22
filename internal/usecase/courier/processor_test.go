package courier

import (
	"context"
	"errors"
	"testing"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
	"github.com/Racuwcka/service-courier/internal/handlers/worker/order"
)

const testProcessorOrderID = "123e4567-e89b-12d3-a456-426614174000"

type mockProvider struct {
	syncOrderFunc    func(ctx context.Context, orderID string) error
	updateStatusFunc func(ctx context.Context, orderID string, status string) error
}

func (m *mockProvider) SyncOrder(ctx context.Context, orderID string) error {
	if m.syncOrderFunc != nil {
		return m.syncOrderFunc(ctx, orderID)
	}
	return nil
}

func (m *mockProvider) UpdateStatus(ctx context.Context, orderID string, status string) error {
	if m.updateStatusFunc != nil {
		return m.updateStatusFunc(ctx, orderID, status)
	}
	return nil
}

func TestProcessor_ProcessOrderStatusChanged_CreatedStatus(t *testing.T) {
	orderID := testProcessorOrderID
	calledSyncOrder := false
	calledUpdateStatus := false

	mock := &mockProvider{
		syncOrderFunc: func(ctx context.Context, id string) error {
			if id != orderID {
				t.Errorf("SyncOrder called with wrong ID: got %s, want %s", id, orderID)
			}
			calledSyncOrder = true
			return nil
		},
		updateStatusFunc: func(ctx context.Context, id string, status string) error {
			calledUpdateStatus = true
			return nil
		},
	}

	processor := New(mock)
	ctx := context.Background()

	event := order.StatusChanged{
		OrderID: orderID,
		Status:  entity.OrderStatusCreated,
	}

	err := processor.ProcessOrderStatusChanged(ctx, event)
	if err != nil {
		t.Fatalf("ProcessOrderStatusChanged() error = %v, want nil", err)
	}

	if !calledSyncOrder {
		t.Error("ProcessOrderStatusChanged() did not call SyncOrder for 'created' status")
	}

	if calledUpdateStatus {
		t.Error("ProcessOrderStatusChanged() should not call UpdateStatus for 'created' status")
	}
}

func TestProcessor_ProcessOrderStatusChanged_SyncOrderError(t *testing.T) {
	orderID := testProcessorOrderID
	expectedError := errors.New("sync order failed")

	mock := &mockProvider{
		syncOrderFunc: func(ctx context.Context, id string) error {
			return expectedError
		},
	}

	processor := New(mock)
	ctx := context.Background()

	event := order.StatusChanged{
		OrderID: orderID,
		Status:  entity.OrderStatusCreated,
	}

	err := processor.ProcessOrderStatusChanged(ctx, event)
	if err == nil {
		t.Fatal("ProcessOrderStatusChanged() error = nil, want error")
	}

	if !errors.Is(err, expectedError) {
		t.Errorf("ProcessOrderStatusChanged() error = %v, want %v", err, expectedError)
	}
}

func TestProcessor_ProcessOrderStatusChanged_UpdateStatusError(t *testing.T) {
	orderID := testProcessorOrderID
	expectedError := errors.New("update status failed")

	mock := &mockProvider{
		updateStatusFunc: func(ctx context.Context, id string, status string) error {
			return expectedError
		},
	}

	processor := New(mock)
	ctx := context.Background()

	event := order.StatusChanged{
		OrderID: orderID,
		Status:  entity.OrderStatusCompleted,
	}

	err := processor.ProcessOrderStatusChanged(ctx, event)
	if err == nil {
		t.Fatal("ProcessOrderStatusChanged() error = nil, want error")
	}

	if !errors.Is(err, expectedError) {
		t.Errorf("ProcessOrderStatusChanged() error = %v, want %v", err, expectedError)
	}
}
