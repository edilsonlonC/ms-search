package kafka_messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"ms-search-products/internal/adapters/logger"
	repositories_impl "ms-search-products/internal/adapters/repositories"
	"ms-search-products/internal/core/domain/models"
	"ms-search-products/internal/core/ports/repositories"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader            *kafka.Reader
	productRepository repositories.ProductRepository
}

func (c *Consumer) Consume(ctx context.Context, message chan string) {

	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Println(err)
		}
		select {
		case <-ctx.Done():
			return
		case message <- string(msg.Value):
		}
	}

}
func (c *Consumer) Connect() {
	c.reader = kafka.NewReader(
		kafka.ReaderConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "products",
			GroupID: "product-consumer-group",
		},
	)

}
func NewConsumer() *Consumer {
	consumer := Consumer{
		reader: nil,
	}
	return &consumer
}
func (c *Consumer) StartConsumer(ctx context.Context, message chan string) {
	c.Connect()
	c.Consume(ctx, message)
}

func StoreMessage(ctx context.Context) {
	logger := logger.NewLogger()
	pr := repositories_impl.NewElasticRepository(logger)
	consumer := NewConsumer()
	message := make(chan string)
	go consumer.StartConsumer(ctx, message)
	go func() {
		for msg := range message {
			product := models.Product{}
			json.Unmarshal([]byte(msg), &product)
			fmt.Printf("Received message: %+v\n", product)
			pr.CreateProduct(ctx, product)
			fmt.Printf("Message processed: %+v\n", product)
		}
	}()

}
