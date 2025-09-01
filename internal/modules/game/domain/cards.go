package domain

import (
	"math/rand/v2"
)

type Card string

const (
	Card6  Card = "6"
	Card7  Card = "7"
	Card8  Card = "8"
	Card9  Card = "9"
	Card10 Card = "10"
	CardJ  Card = "j"
	CardQ  Card = "q"
	CardK  Card = "k"
	CardA  Card = "a"
)

type Deck []Card

var BaseDeck = []Card{
	Card6, Card7, Card8, Card9, Card10, CardJ, CardQ, CardK, CardA,
	Card6, Card7, Card8, Card9, Card10, CardJ, CardQ, CardK, CardA,
	Card6, Card7, Card8, Card9, Card10, CardJ, CardQ, CardK, CardA,
	Card6, Card7, Card8, Card9, Card10, CardJ, CardQ, CardK, CardA,
}

func NewDeck() Deck {
	deck := make([]Card, len(BaseDeck))
	copy(deck, BaseDeck)

	rand.Shuffle(len(BaseDeck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})

	return deck
}

func (d *Deck) GetCards(count int) []Card {
	res := make([]Card, count)

	copy(res, (*d)[len(*d)-count:])
	*d = (*d)[:len(*d)-count]

	return res
}
