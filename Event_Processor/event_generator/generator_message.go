package eventgenerator

import (
	"encoding/json"

	"hockey/Event_Processor/models"
)

func GenerateEventMessage(event models.HockeyEvent) ([]byte, error){
	jsonEvent, err := json.Marshal(event)
	if err != nil{
		return nil, err
	}
	return jsonEvent, nil
}
