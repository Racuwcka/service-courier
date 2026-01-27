package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/dig"

	"github.com/Racuwcka/service-courier/internal/config"
	ordergateway "github.com/Racuwcka/service-courier/internal/gateway/order"
	"github.com/Racuwcka/service-courier/internal/handlers/worker/order"
	courierrepo "github.com/Racuwcka/service-courier/internal/repository/courier"
	courierservice "github.com/Racuwcka/service-courier/internal/usecase/courier"
	ordervalidator "github.com/Racuwcka/service-courier/internal/usecase/order"
	"github.com/Racuwcka/service-courier/pkg/client/postgresclient"
)

func main() {
	c := dig.New()

	_ = c.Provide(config.MustLoad)                                                  // Конфиг
	_ = c.Provide(postgresclient.New, dig.As(new(postgresclient.Client)))           // PostgreSQL client
	_ = c.Provide(courierrepo.New, dig.As(new(courierservice.Provider)))            // Repository
	_ = c.Provide(courierservice.New, dig.As(new(order.EventProcessor)))            // Usecase Processor
	_ = c.Provide(ordergateway.New, dig.As(new(ordervalidator.Fetcher)))            // Gateway реализует Fetcher
	_ = c.Provide(ordervalidator.NewValidator, dig.As(new(order.ValidatorService))) // Usecase ValidatorService
	_ = c.Provide(provideOrderConsumer)                                             // Consumer для order status changed

	err := c.Invoke(func(consumer *order.Consumer) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		log.Println("order status changed worker started")

		go consumer.Start(ctx)

		<-ctx.Done()
		log.Println("shutting down worker...")

		if err := consumer.Close(); err != nil {
			log.Printf("error closing consumer: %v", err)
		}

		log.Println("worker stopped")
		return nil
	})
	if err != nil {
		log.Fatalf("failed to start worker: %v", err)
	}
}

func provideOrderConsumer(cfg *config.Config, processor order.EventProcessor, validator order.ValidatorService) (*order.Consumer, error) {
	consumer, err := order.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.OrderTopic,
		"courier-service-order-group",
		processor,
		validator,
	)
	if err != nil {
		return nil, err
	}

	return consumer, nil
}
