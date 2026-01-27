package order

import (
	"context"
	"log"

	"github.com/IBM/sarama"
)

type Consumer struct {
	group   sarama.ConsumerGroup
	topic   string
	handler sarama.ConsumerGroupHandler
}

func NewConsumer(brokers []string, topic, groupID string, processor EventProcessor, validator ValidatorService) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.Consumer.Return.Errors = true

	group, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		return nil, err
	}

	handler := NewHandler(processor, validator)

	return &Consumer{
		group:   group,
		topic:   topic,
		handler: handler,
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
