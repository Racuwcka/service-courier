package order

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Racuwcka/service-courier/internal/config"
	"github.com/Racuwcka/service-courier/internal/usecase/order"
)

const testOrderID = "123e4567-e89b-12d3-a456-426614174000"

func TestOrderGateway_FetchByID_Success(t *testing.T) {
	orderID := testOrderID
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/public/api/v1/order/" + orderID
		if r.URL.Path != expectedPath {
			t.Errorf("expected path %s, got %s", expectedPath, r.URL.Path)
		}

		if r.Method != http.MethodGet {
			t.Errorf("expected method GET, got %s", r.Method)
		}

		response := order.Response{
			ID:     orderID,
			Status: "created",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("failed to encode response: %v", err)
		}
	}))
	defer mockServer.Close()

	cfg := &config.Config{
		OrderService: config.OrderServiceConfig{
			BaseURL: mockServer.URL,
			Timeout: 5,
		},
	}
	gw := New(cfg)

	ctx := context.Background()
	response, err := gw.FetchByID(ctx, orderID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response == nil || response.ID != orderID {
		t.Fatalf("expected response with ID %s, got %v", orderID, response)
	}
}

func TestOrderGateway_FetchByID_NotFound(t *testing.T) {
	orderID := testOrderID
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	cfg := &config.Config{
		OrderService: config.OrderServiceConfig{
			BaseURL: mockServer.URL,
			Timeout: 5,
		},
	}
	gw := New(cfg)

	ctx := context.Background()
	_, err := gw.FetchByID(ctx, orderID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "order "+orderID+" not found" {
		t.Errorf("expected 'order not found' error, got %v", err)
	}
}

func TestOrderGateway_FetchByID_EmptyBaseURL(t *testing.T) {
	cfg := &config.Config{
		OrderService: config.OrderServiceConfig{
			BaseURL: "",
			Timeout: 5,
		},
	}
	gw := New(cfg)

	ctx := context.Background()
	response, err := gw.FetchByID(ctx, "any-id")
	if err != nil {
		t.Fatalf("expected no error when baseURL is empty, got %v", err)
	}
	if response == nil || response.ID != "any-id" {
		t.Fatalf("expected response with ID 'any-id', got %v", response)
	}
}
