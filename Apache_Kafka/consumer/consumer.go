package consumer

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader  *kafka.Reader
	ctx     context.Context
	cancel  context.CancelFunc
}

func NewKafkaConsumer(topic, groupID string, brokers []string) (*Consumer, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("brokers list cannot be empty")
	}
	if topic == "" {
		return nil, fmt.Errorf("topic cannot be empty")
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		reader:  reader,
		ctx:     ctx,
		cancel:  cancel,
	}, nil
}

func (c *Consumer) ReadMessage()([]byte, error){
	message, err := c.reader.ReadMessage(c.ctx)
	if err!=nil{
		return nil, err
	}
	return message.Value, nil
}

func (c *Consumer) Close()error{
	if err := c.reader.Close(); err!=nil{
		return err
	}
	return nil
}