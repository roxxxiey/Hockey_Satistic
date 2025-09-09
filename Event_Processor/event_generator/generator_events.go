package eventgenerator

import (
	"fmt"
	"math/rand"
	"time"

	"hockey/Event_Processor/models"

)

var eventsWeights = map[string]int{
	models.EventTypeShot: 		40,
	models.EventTypeSave: 		20,
	models.EventTypeFaceoff: 	15,
	models.EventTypeHit: 		10,
	models.EventTypeWhistle: 	8,
	models.EventTypePenalty: 	5,
	models.EventTypeGoal: 		2,
}

// GenerateEvent
func GenerateEvent(game models.Game) (models.HockeyEvent, error){

	if !game.IsRunning{
		return models.HockeyEvent{}, fmt.Errorf("game is not running")
	}

	eventType := weightedRandomEvent(eventsWeights)

	team := selectRandomTeam(&game)
	player := selectRandomPlayer(&game, team)

	gameTime := advanceGameTime(&game)

	event := models.HockeyEvent{
		EventID: generateEventID(eventType),
		GameID: game.GameID,
		EventType: eventType,
		Period: game.Period,
		PeriodTime: forwardPeriodTime(gameTime),
		TimeStamp: time.Now(),
		Player: player.PlayerName,
		PlayerID: fmt.Sprintf("%d", player.PlayerID),
	}
	  
	return event, nil
}

// weightedRandomEvent - выьирает случайно игровой момент
func weightedRandomEvent(weights map[string]int) string {
	total := 0
	for _, weight := range weights {
		total += weight
	}

	random := rand.Intn(total)
	current := 0

	for eventType, weight := range weights {
		current += weight
		if random < current {
			return eventType
		}
	}
	return models.EventTypeShot // fallback
}

// selectRandomTeam
func selectRandomTeam(game *models.Game) string{
	teams := []string{game.TeamHome, game.TeamAway}
	return teams[rand.Intn(len(teams))]
}

// selectRandomPlayer
func selectRandomPlayer(game *models.Game, team string) models.Player{
	players := game.Players[team]
	return players[rand.Intn(len(players))]
}

// advanceGameTime
func advanceGameTime(game *models.Game) time.Duration{
	timeAdvance := time.Duration(rand.Intn(25)+5)*time.Second
	game.GameTime += timeAdvance

	if game.GameTime >= 20 * time.Minute{
		game.Period ++
		game.GameTime = 0
		if game.Period > 3{
			game.IsRunning = false
		}
	}
	return game.GameTime
}

// generateEventID
func generateEventID(event string) string{
	return fmt.Sprintf("%s_%d", event, time.Now().UnixNano())
}

// forwardPeriodTime
func forwardPeriodTime(gameTime time.Duration) string{
	minutes := int(gameTime.Minutes())
	seconds := int(gameTime.Seconds())
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

