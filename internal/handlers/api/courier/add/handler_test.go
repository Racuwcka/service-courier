package add

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Racuwcka/service-courier/internal/handlers/api/types/transport"
)

type mockProvider struct {
	createFunc func(ctx context.Context, name string) (string, error)
}

func (m *mockProvider) Create(ctx context.Context, name string) (string, error) {
	if m.createFunc != nil {
		return m.createFunc(ctx, name)
	}
	return "", errors.New("not implemented")
}

func TestHandler_Create_Success(t *testing.T) {
	courierID := "123e4567-e89b-12d3-a456-426614174000"
	courierName := "Test Courier"

	mock := &mockProvider{
		createFunc: func(ctx context.Context, name string) (string, error) {
			if name != courierName {
				t.Errorf("Create called with wrong name: got %s, want %s", name, courierName)
			}
			return courierID, nil
		},
	}

	handler := New(mock)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	reqBody := transport.StoreRequest{
		Name: courierName,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/courier", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Create() status code = %d, want %d", w.Code, http.StatusOK)
	}

	var response transport.StoreResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.CourierID != courierID {
		t.Errorf("Create() courierID = %s, want %s", response.CourierID, courierID)
	}

	if response.Status != "OK" {
		t.Errorf("Create() status = %s, want OK", response.Status)
	}
}

func TestHandler_Create_EmptyName(t *testing.T) {
	mock := &mockProvider{
		createFunc: func(ctx context.Context, name string) (string, error) {
			t.Error("Create should not be called with empty name")
			return "", nil
		},
	}

	handler := New(mock)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	reqBody := transport.StoreRequest{
		Name: "", // Пустое имя
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/courier", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("Create() status code = %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}

	var response struct {
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Status != "Error" {
		t.Errorf("Create() status = %s, want Error", response.Status)
	}
}
