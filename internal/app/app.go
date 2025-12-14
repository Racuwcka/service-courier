package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/dig"

	"github.com/Racuwcka/service-courier/internal/config"
	"github.com/Racuwcka/service-courier/internal/http-server/handlers/courier/add"
	"github.com/Racuwcka/service-courier/internal/http-server/handlers/courier/router"
	courierservice "github.com/Racuwcka/service-courier/internal/http-server/usecase/courier"
	"github.com/Racuwcka/service-courier/internal/kafka"
	"github.com/Racuwcka/service-courier/internal/repository/courier"
	"github.com/Racuwcka/service-courier/pkg/client/postgresclient"
)

func NewApp() {
	c := dig.New()

	_ = c.Provide(provideConfig)
	// todo: logger

	_ = c.Provide(providePool)
	_ = c.Provide(provideRepo, dig.As(new(courierservice.Provider)))
	_ = c.Provide(courierservice.New, dig.As(new(kafka.Service)))
	_ = c.Provide(provideConsumer)

	_ = c.Provide(provideRepo, dig.As(new(add.Provider)))
	_ = c.Provide(add.New)
	_ = c.Provide(provideHandlerRoute)
	_ = c.Provide(provideRouter)

	err := c.Invoke(func(r *chi.Mux, cfg *config.Config, h *router.CourierHandlers, consumer *kafka.Consumer) error {
		r.Mount("/courier", h.Routes())

		srv := &http.Server{
			Addr:    ":" + strconv.Itoa(cfg.App.Port),
			Handler: r,
		}

		shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		// ---- START KAFKA ----
		go consumer.Start(shutdownCtx)

		// ---- START HTTP ----
		go func() {
			log.Println("service started on port", cfg.App.Port)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen and serve: %v", err)
			}
		}()

		// ---- WAIT ----
		<-shutdownCtx.Done()
		log.Println("shutting down gracefully...")

		ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = consumer.Close()
		if err := srv.Shutdown(ctxTimeout); err != nil {
			log.Fatalf("server forced to shutdown: %v", err)
		}

		log.Println("server stopped")
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
}

func provideConfig() *config.Config {
	return config.MustLoad()
}

func provideHandlerRoute(add *add.Handler) *router.CourierHandlers {
	return router.New(add)
}

func provideRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	return r
}

func provideConsumer(cfg *config.Config, service kafka.Service) *kafka.Consumer {
	c, err := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.OrderTopic,
		"courier-service-group",
		service,
	)

	if err == nil {
		return c
	}

	log.Printf("failed to init sarama producer, fallback to noop: %v", err)

	return &kafka.Consumer{}
}

func providePool(cfg *config.Config) *pgxpool.Pool {
	return postgresclient.New(cfg)

}

func provideRepo(p *pgxpool.Pool) *courier.Repo {
	return courier.New(p)
}
