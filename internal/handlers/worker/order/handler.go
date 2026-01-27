package order

import (
	"context"
	"encoding/json"
	"log"

	"github.com/IBM/sarama"
)

type EventProcessor interface {
	ProcessOrderStatusChanged(ctx context.Context, event StatusChanged) error
}

type ValidatorService interface {
	ValidateOrder(ctx context.Context, orderID string) error
}

type Handler struct {
	processor EventProcessor
	validator ValidatorService
}

func NewHandler(processor EventProcessor, validator ValidatorService) *Handler {
	return &Handler{
		processor: processor,
		validator: validator,
	}
}

func (h *Handler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		log.Printf("kafka message: topic=%s partition=%d offset=%d %s",
			msg.Topic, msg.Partition, msg.Offset, string(msg.Value),
		)

		var event StatusChanged
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("failed to decode kafka message: %v", err)
			continue
		}

		log.Printf("unmarshaled data: %s", event)

		if err := h.validator.ValidateOrder(session.Context(), event.OrderID); err != nil {
			log.Printf("failed to validate order %s: %v", event.OrderID, err)
			continue
		}

		if err := h.processor.ProcessOrderStatusChanged(session.Context(), event); err != nil {
			log.Printf("error: %v", err)
			continue
		}

		session.MarkMessage(msg, "")
	}

	return nil
}

func (h *Handler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *Handler) Cleanup(sarama.ConsumerGroupSession) error { return nil }
