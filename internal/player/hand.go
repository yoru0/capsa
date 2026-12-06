package player

import (
	"slices"

	"github.com/yoru0/capsa/internal/deck"
)

func (p *Player) RemoveCards(picks []int) {
	var kept deck.Deck
	for i, c := range p.Hand {
		if !slices.Contains(picks, i) {
			kept = append(kept, c)
		}
	}
	p.Hand = kept
}
