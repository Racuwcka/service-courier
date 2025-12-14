package courier

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Racuwcka/service-courier/pkg/client/postgresclient"
)

type Repo struct {
	client postgresclient.Client
}

func New(c postgresclient.Client) *Repo {
	return &Repo{client: c}
}

func (r *Repo) Create(ctx context.Context, name string) (string, error) {
	q := `INSERT INTO public.couriers (name) VALUES ($1) RETURNING id`

	var courierId string
	if err := r.client.QueryRow(ctx, q, name).Scan(&courierId); err != nil {
		return "", err
	}

	return courierId, nil
}

func (r *Repo) SyncOrder(ctx context.Context, orderId string) error {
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

	var courierId uuid.UUID

	err = tx.QueryRow(ctx, `
		SELECT c.id
		FROM public.couriers c
		WHERE NOT EXISTS (
    		SELECT 1
    		FROM courier.public.courier_orders co
    		WHERE co.courier_id = c.id
      		AND co.status IN ('created','pending','confirmed','cooking','delivering')
		)
		FOR UPDATE OF c SKIP LOCKED
		LIMIT 1
	`).Scan(&courierId)

	if err != nil {
		// Если свободного курьера нет, то отправляем заказ в очередь
		if errors.Is(err, pgx.ErrNoRows) {
			log.Println("нет свободных курьеров")

			if _, err = tx.Exec(ctx, `
				INSERT INTO public.waiting_orders (order_id) VALUES ($1)
			`, orderId); err != nil {
				return err
			}

			return nil
		}
		return err
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO public.courier_orders (courier_id, order_id, status)
		VALUES ($1, $2, 'created')
	`, courierId, orderId); err != nil {
		return err
	}

	return nil
}

func (r *Repo) UpdateStatus(ctx context.Context, orderId string, status string) error {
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
	`, status, orderId); err != nil {
		return err
	}

	return nil

}
