package order

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/render"

	"github.com/Racuwcka/service-courier/internal/config"
	ordervalidator "github.com/Racuwcka/service-courier/internal/usecase/order"
)

type Gateway struct {
	client  *http.Client
	baseURL string
}

func New(cfg *config.Config) *Gateway {
	timeout := time.Duration(cfg.OrderService.Timeout) * time.Second
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	return &Gateway{
		client: &http.Client{
			Timeout: timeout,
		},
		baseURL: cfg.OrderService.BaseURL,
	}
}

func (g *Gateway) FetchByID(ctx context.Context, orderID string) (*ordervalidator.Response, error) {
	if g.baseURL == "" {
		log.Printf("[gateway] order validation skipped: baseURL not configured, orderID=%s", orderID)
		return &ordervalidator.Response{ID: orderID}, nil
	}

	url := fmt.Sprintf("%s/public/api/v1/order/%s", g.baseURL, orderID)
	log.Printf("[gateway] fetching order from order-service: orderID=%s, url=%s", orderID, url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}
	defer func() {
		if closeErr := res.Body.Close(); closeErr != nil {
			log.Printf("[gateway] failed to close response body: %v", closeErr)
		}
	}()

	log.Printf("[gateway] order-service response: orderID=%s, status=%d", orderID, res.StatusCode)

	if res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("order %s not found", orderID)
	}

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("order service returned status %d: %s", res.StatusCode, string(body))
	}

	var orderResponse ordervalidator.Response
	if err = render.DecodeJSON(res.Body, &orderResponse); err != nil {
		return nil, fmt.Errorf("failed to decode order response: %w", err)
	}

	log.Printf("[gateway] order fetched successfully: orderID=%s, status=%s", orderID, orderResponse.Status)
	return &orderResponse, nil
}
