package main

import (
	"log"

	"github.com/segmentio/kafka-go"

	"hockey/Apache_Kafka/producer"
	eventgenerator "hockey/Event_Processor/event_generator"
	"hockey/Event_Processor/models"
	playersgenerator "hockey/Event_Processor/players_generator"
)

func main() {

	brokers := []string{"localhost"}
	producer, err := producer.NewKafkaProdicer("hockey", brokers, &kafka.RoundRobin{})
	if err!=nil {
		log.Fatal(err)
	}

	players := map[string][]models.Player{
		"Boston Bruins": playersgenerator.GenerateTeam("Boston Bruins"),
		"Toronto Maple Leafs": playersgenerator.GenerateTeam("Toronto Maple Leafs"),
	}

	game := &models.Game{
		GameID:    "BOS_vs_TOR_20240908",
		GameTime:  0,
		TeamHome:  "Boston Bruins",
		TeamAway:  "Toronto Maple Leafs",
		ScoreHome: 0,
		ScoreAway: 0,
		Period:    1,
		IsRunning: true,
		Players:   players,
	}

	for i:=0; i<10; i++{
		event, err := eventgenerator.GenerateEvent(*game)
		if err != nil {
			log.Fatal(err)
		}
		jsonEvent, err := eventgenerator.GenerateEventMessage(event)
		if err!=nil{
			log.Fatal(err)
		}
		err = producer.WriteMessage(jsonEvent)
		if err!=nil{
			log.Fatal(err)
		}
	}


	log.Println("Отправка закончена")
}