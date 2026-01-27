package get

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
	"github.com/Racuwcka/service-courier/internal/handlers/api/types/transport"
)

type mockProvider struct {
	getFunc func(ctx context.Context, id string) (*entity.Courier, error)
}

func (m *mockProvider) Get(ctx context.Context, id string) (*entity.Courier, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func TestHandler_Get_Success(t *testing.T) {
	courierID := "123e4567-e89b-12d3-a456-426614174000"
	courierName := "Test Courier"
	createdAt := time.Now()

	expectedCourier := &entity.Courier{
		ID:        courierID,
		Name:      courierName,
		CreatedAt: createdAt,
	}

	mock := &mockProvider{
		getFunc: func(ctx context.Context, id string) (*entity.Courier, error) {
			if id != courierID {
				t.Errorf("Get called with wrong ID: got %s, want %s", id, courierID)
			}
			return expectedCourier, nil
		},
	}

	handler := New(mock)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/courier/"+courierID, nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Get() status code = %d, want %d", w.Code, http.StatusOK)
	}

	var response transport.GetResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Status != "OK" {
		t.Errorf("Get() status = %s, want OK", response.Status)
	}

	if response.Courier.ID != courierID {
		t.Errorf("Get() courier.ID = %s, want %s", response.Courier.ID, courierID)
	}

	if response.Courier.Name != courierName {
		t.Errorf("Get() courier.Name = %s, want %s", response.Courier.Name, courierName)
	}
}

func TestHandler_Get_NotFound(t *testing.T) {
	courierID := "123e4567-e89b-12d3-a456-426614174000"

	mock := &mockProvider{
		getFunc: func(ctx context.Context, id string) (*entity.Courier, error) {
			return nil, pgx.ErrNoRows
		},
	}

	handler := New(mock)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/courier/"+courierID, nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Get() status code = %d, want %d", w.Code, http.StatusInternalServerError)
	}

	var response struct {
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Status != "Error" {
		t.Errorf("Get() status = %s, want Error", response.Status)
	}

	if response.Error != "get courier failed" {
		t.Errorf("Get() error = %s, want 'get courier failed'", response.Error)
	}
}
