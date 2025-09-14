package kafka

import (
	"context"
	"encoding/json"
	"log"

	"orders_ddd/internal/application/service"
	"orders_ddd/internal/domain/model"
	"orders_ddd/pkg/config"

	"github.com/segmentio/kafka-go"
)

func StartConsumer(ctx context.Context, orderService *service.OrderService) {
	cfg := config.LoadConfig()
    
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers:   cfg.KafkaBrokers,
        Topic:     "orders",
        GroupID:   "order-service-group",
    })

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading message: %v", err)
			continue
		}

		var order model.Order
		if err := json.Unmarshal(msg.Value, &order); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		if err := orderService.CreateOrder(&order); err != nil {
			log.Printf("Error saving order: %v", err)
		} else {
			log.Printf("Order saved: %s", order.OrderUID)
		}
	}
}
