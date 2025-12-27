package messaging

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type Consumer interface {
	Consume(ctx context.Context, message chan string)
	Connect() *kafka.Reader
}
