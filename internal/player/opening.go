package player

import (
	"slices"

	"github.com/yoru0/capsa/internal/deck"
)

var ThreeOfSpades = deck.Card{Rank: deck.Three, Suit: deck.Spades}

func (p Players) FirstToPlay() int {
	for i := range p {
		if slices.Contains(p[i].Hand, ThreeOfSpades) {
			return i
		}
	}
	return -1
}

func (p Players) DiscardThrees() []deck.Deck {
	threes := make([]deck.Deck, len(p))
	isThree := func(c deck.Card) bool { return c.Rank == deck.Three }
	for i := range p {
		for _, c := range p[i].Hand {
			if isThree(c) {
				threes[i] = append(threes[i], c)
			}
		}
		p[i].Hand = slices.DeleteFunc(p[i].Hand, isThree)
	}
	return threes
}
