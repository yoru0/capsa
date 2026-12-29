package player

import (
	"cmp"
	"slices"

	"github.com/yoru0/capsa/internal/deck"
)

func (p Players) FirstToPlay() int {
	first := -1
	var lowest deck.Card
	for i := range p {
		for _, c := range p[i].Hand {
			if first == -1 || lower(c, lowest) {
				first, lowest = i, c
			}
		}
	}
	return first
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

func lower(a, b deck.Card) bool {
	return cmp.Or(cmp.Compare(a.Rank, b.Rank), cmp.Compare(a.Suit, b.Suit)) < 0
}
