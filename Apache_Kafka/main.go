package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/net/context"

	"hockey/Apache_Kafka/consumer"
)

func main() {
	brokers := []string{"localhost"}
	consumer, err := consumer.NewKafkaConsumer("hockey", "Game-1", brokers,)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func(){
		for{
			select{
			case <- ctx.Done():
				log.Println("Завершение чтения")
				return
			default:
				message, err := consumer.ReadMessage()
				if err!=nil{
					log.Printf("Error reading message: %v", err)
					continue
				}
				log.Println(string(message))
			}
		}
	}()

	log.Println("Consumer started. Press Ctrl+C to stop...")

	<-sigChan
	log.Println("Shutting down consumer...")
	cancel() // Отменяем контекст
}