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
	"go.uber.org/dig"

	"github.com/Racuwcka/service-courier/internal/config"
	addhandlercourier "github.com/Racuwcka/service-courier/internal/handlers/api/courier/add"
	gethandlercourier "github.com/Racuwcka/service-courier/internal/handlers/api/courier/get"
	"github.com/Racuwcka/service-courier/internal/handlers/api/courier/router"
	"github.com/Racuwcka/service-courier/internal/repository/courier"
	"github.com/Racuwcka/service-courier/pkg/client/postgresclient"
)

func NewApp() int {
	c := dig.New()

	_ = c.Provide(config.MustLoad)
	// todo: logger

	_ = c.Provide(postgresclient.New, dig.As(new(postgresclient.Client)))
	_ = c.Provide(courier.New,
		dig.As(new(addhandlercourier.Provider)),
		dig.As(new(gethandlercourier.Provider)),
	)

	_ = c.Provide(addhandlercourier.New)
	_ = c.Provide(gethandlercourier.New)
	_ = c.Provide(router.ProvideHandlers)
	_ = c.Provide(provideRouter)

	err := c.Invoke(func(r *chi.Mux, cfg *config.Config, h *router.CourierHandlers) error {
		r.Mount("/public/api/v1", h.Routes())

		srv := &http.Server{
			Addr:              ":" + strconv.Itoa(cfg.App.Port),
			Handler:           r,
			ReadHeaderTimeout: 5 * time.Second,
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		// ---- START HTTP ----
		go func() {
			log.Println("service started on port", cfg.App.Port)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen and serve: %v", err)
			}
		}()

		// ---- WAIT ----
		<-ctx.Done()
		log.Println("shutting down gracefully...")

		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("server forced to shutdown: %v", err)
		}

		log.Println("server stopped")
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	return 0
}

func provideRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	return r
}
