package domain

import "testing"

func TestGenerateNewDeck(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 36 {
		t.Errorf("expected 52 cards, got %d", len(deck))
	}

	t.Logf("Deck: %v", deck)
}

func TestGetCards(t *testing.T) {
	deck := NewDeck()
	cards := deck.GetCards(5)

	if len(cards) != 5 {
		t.Errorf("expected 5 cards, got %d", len(cards))
	}

	if len(deck) != 36-5 {
		t.Errorf("expected %d cards, got %d", 36-5, len(deck))
	}
}
