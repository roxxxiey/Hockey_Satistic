package producer

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"

)

type Producer struct{
	writer 		*kafka.Writer
	ctx 		context.Context
	cancel 		context.CancelFunc
}

func NewKafkaProdicer(topic string, brokers []string, balancer kafka.Balancer)(*Producer, error){
	if len(brokers) == 0 {
		return nil, fmt.Errorf("brokers list cannot be empty")
	}
	if topic == "" {
		return nil, fmt.Errorf("topic cannot be empty")
	}

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: brokers,
		Topic: topic,
		Balancer: balancer,
	})

	ctx, cancel := context.WithCancel(context.Background())

	return &Producer{
		writer: writer,
		ctx: ctx,
		cancel: cancel,
	}, nil
}

func (p *Producer) WriteMessage(message []byte)error{
	if err := p.writer.WriteMessages(p.ctx, kafka.Message{
		Value: message,
	}); err!=nil{
		return err
	}
	return nil
}

func (p *Producer) Close ()error{
	if err:= p.writer.Close();err!=nil{
		return err
	}
	return nil
}