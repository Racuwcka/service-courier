package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/IBM/sarama"
)

type Consumer struct {
	group   sarama.ConsumerGroup
	topic   string
	handler *Handler
}

func NewConsumer(brokers []string, topic, groupID string, s Service) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.Consumer.Return.Errors = true

	group, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		log.Fatalf("failed to init sarama consumer: %v", err)
	}

	return &Consumer{
		group: group,
		topic: topic,
		handler: &Handler{
			service: s,
		},
	}, nil
}

func (c *Consumer) Start(ctx context.Context) {
	log.Println("sarama consumer started")

	go func() {
		for err := range c.group.Errors() {
			log.Println("kafka error:", err)
		}
	}()

	for {
		if err := c.group.Consume(ctx, []string{c.topic}, c.handler); err != nil {
			log.Println("consume error:", err)
		}

		if ctx.Err() != nil {
			log.Println("context cancelled, stopping consumer...")
			return
		}
	}
}

func (c *Consumer) Close() error {
	return c.group.Close()
}

// =======================
// HANDLER
// =======================

type Service interface {
	SyncOrder(ctx context.Context, orderId string) error
	UpdateStatus(ctx context.Context, orderId string, status string) error
}

type Handler struct {
	service Service
}

func (h *Handler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *Handler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *Handler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {

	for msg := range claim.Messages() {
		log.Printf("kafka message: topic=%s partition=%d offset=%d %s",
			msg.Topic, msg.Partition, msg.Offset, string(msg.Value),
		)

		var event OrderStatusChanged
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("failed to decode kafka message: %v", err)
			continue
		}

		log.Printf("unmarshaled data: %s", event)

		if event.Status == "created" {
			log.Printf("creating order, id: %s", event.OrderId)
			if err := h.service.SyncOrder(context.Background(), event.OrderId); err != nil {
				log.Printf("failed sync order, data: %s, error: %v", event, err)
				return err
			}
		} else {
			log.Printf("change status order, id: %s, status: %s", event.OrderId, event.Status)
			if err := h.service.UpdateStatus(context.Background(), event.OrderId, event.Status); err != nil {
				log.Printf("failed update status order, data: %s, error: %v", event, err)
				return err
			}
		}

		session.MarkMessage(msg, "")
	}

	return nil
}
