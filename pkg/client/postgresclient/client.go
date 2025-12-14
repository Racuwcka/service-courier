package postgresclient

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Racuwcka/service-courier/internal/config"
)

type Client interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

func New(cfg *config.Config) *pgxpool.Pool {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Repo.User,
		cfg.Repo.Password,
		cfg.Repo.Host,
		cfg.Repo.Port,
		cfg.Repo.Name,
	)

	var pool *pgxpool.Pool
	var err error

	for i := 1; i <= 10; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		pool, err = pgxpool.New(ctx, dsn)
		if err == nil {
			err = pool.Ping(ctx)
		}
		cancel()

		if err == nil {
			log.Println("postgres connected")
			return pool
		}

		log.Printf("postgres not ready (%d/10): %v", i, err)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("failed to connect to postgres after retries: %v", err)
	return nil
}
