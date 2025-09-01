package domain

import "go.mongodb.org/mongo-driver/v2/bson"

type Player struct {
	ID    bson.ObjectID `bson:"_id"`
	Cards []Card        `bson:"cards"`
}

func NewPlayer(id bson.ObjectID) Player {
	return Player{
		ID:    id,
		Cards: make([]Card, 0),
	}
}

func (p *Player) AddCards(cards ...Card) {
	p.Cards = append(p.Cards, cards...)
}
