package models

import "time"

const (
    EventTypeShot     = "shot"
    EventTypeGoal     = "goal"
    EventTypeSave     = "save"
    EventTypeFaceoff  = "faceoff"
    EventTypePenalty  = "penalty"
    EventTypeWhistle  = "whistle"
    EventTypeHit      = "hit"
)

type HockeyEvent struct {
	EventID    			string 						`json:"event_id"`
	GameID     			string 						`json:"game_id"`
	EventType  			string 						`json:"event_type"`
	Period     			int 						`json:"period"`
	PeriodTime 			string 						`json:"period_time"`
	TimeStamp  			time.Time 					`json:"timestamp"`
	Team 				string 						`json:"team"`
	Player 				string 						`json:"player"`
	PlayerID 			string 						`json:"player_id"`
	AdditionalInfo 		map[string]interface{} 		`json:"additional_info,omitempty"`
}

type Game struct{
	GameID 		string				`json:game_id`
	GameTime 	time.Duration		`json:game_time`
	TeamHome 	string				`json:team_home`
	TeamAway 	string				`json:team_away`
	ScoreHome   int                 `json:"score_home"`
    ScoreAway   int                 `json:"score_away"`
	Period      int                 `json:"period"`
	Players 	map[string][]Player	`json:players`
	IsRunning 	bool				`json:is_runnig`
}

type Player struct{
	PlayerID 		int 	`json:"player_id"`
	PlayerName 		string 	`json:"player_name`
	PlayerNumber 	string 	`json:"player_number"`
	PlayerPosition 	string	`json:"player_position`
	Team 			string	`json:"player_team`
}