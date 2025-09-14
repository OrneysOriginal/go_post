package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"orders_ddd/internal/domain/model"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        "orders",
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
		},
	}
}

func (p *Producer) SendOrder(order *model.Order) error {
	data, err := json.Marshal(order)
	if err != nil {
		return err
	}

	err = p.writer.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte(order.OrderUID),
			Value: data,
		},
	)

	if err != nil {
		return err
	}

	log.Printf("Order sent to Kafka: %s", order.OrderUID)
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
