package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type State string

const (
	StateCreated       State = "created"
	StateReadyForStart State = "ready_for_start"
	StateGame          State = "game"
	StateFinished      State = "finished"
)

type Room struct {
	ID              bson.ObjectID   `bson:"_id"`
	CreatorPlayerID bson.ObjectID   `bson:"creator_player_id"`
	PlayerIDs       []bson.ObjectID `bson:"player_ids"`
	Stake           int             `bson:"stake"`
	Status          State           `bson:"status"`
	MaxPlayers      int             `bson:"max_players"`
	ReadyIDs        []bson.ObjectID `bson:"ready_ids"`
	Observers       []bson.ObjectID `bson:"observers"`
	StartedAt       *time.Time      `bson:"started_at"`
	FinishedAt      *time.Time      `bson:"finished_at"`
	CreatedAt       time.Time       `bson:"created_at"`
}
