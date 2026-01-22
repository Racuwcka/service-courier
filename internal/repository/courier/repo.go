package courier

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Racuwcka/service-courier/internal/domain/entity"
	"github.com/Racuwcka/service-courier/pkg/client/postgresclient"
)

type Repo struct {
	client postgresclient.Client
}

func New(c postgresclient.Client) *Repo {
	return &Repo{client: c}
}

func (r *Repo) Create(ctx context.Context, name string) (string, error) {
	query := `INSERT INTO public.couriers (name) VALUES ($1) RETURNING id`

	var courierId string
	if err := r.client.QueryRow(ctx, query, name).Scan(&courierId); err != nil {
		return "", err
	}

	return courierId, nil
}

func (r *Repo) Get(ctx context.Context, id string) (*entity.Courier, error) {
	query := `SELECT id, name, created_at FROM public.couriers WHERE id = $1`

	var courier entity.Courier
	if err := r.client.QueryRow(ctx, query, id).Scan(&courier.ID, &courier.Name, &courier.CreatedAt); err != nil {
		return nil, err
	}

	return &courier, nil
}

func (r *Repo) SyncOrder(ctx context.Context, orderID string) error {
	tx, err := r.client.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	var courierID uuid.UUID

	activeStatuses := entity.GetActiveStatuses()

	query := `
		SELECT c.id
		FROM public.couriers c
		LEFT JOIN public.courier_orders co ON co.courier_id = c.id 
			AND co.status = ANY($1::order_status[])
		WHERE co.id IS NULL
		FOR UPDATE OF c SKIP LOCKED
		LIMIT 1
	`

	err = tx.QueryRow(ctx, query, activeStatuses).Scan(&courierID)
	if err != nil {
		// Если свободного курьера нет, то отправляем заказ в очередь
		if errors.Is(err, pgx.ErrNoRows) {
			log.Println("нет свободных курьеров")

			if _, err = tx.Exec(ctx, `
				INSERT INTO public.waiting_orders (order_id) VALUES ($1)
			`, orderID); err != nil {
				return err
			}

			return nil
		}
		return err
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO public.courier_orders (courier_id, order_id, status)
		VALUES ($1, $2, $3)
	`, courierID, orderID, entity.OrderStatusCreated.String()); err != nil {
		return err
	}

	return nil
}

func (r *Repo) UpdateStatus(ctx context.Context, orderID string, status string) error {
	tx, err := r.client.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	if _, err = tx.Exec(ctx, `
		UPDATE public.courier_orders
		SET status = ($1)
		WHERE order_id = ($2)
	`, status, orderID); err != nil {
		return err
	}

	return nil
}
