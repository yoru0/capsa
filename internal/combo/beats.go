package combo

import (
	"cmp"

	"github.com/yoru0/capsa/internal/deck"
)

func (c Combo) Beats(prev Combo) bool {
	if len(c.Cards) != len(prev.Cards) {
		return false
	}

	switch len(prev.Cards) {
	case 0:
		return true
	case 1, 2, 3:
		return higher(c.Power, prev.Power)
	case 5:
		if c.Type == prev.Type {
			return higher(c.Power, prev.Power)
		}
		return c.Type > prev.Type
	}
	return false
}

func higher(a, b deck.Card) bool {
	return cmp.Or(cmp.Compare(a.Rank, b.Rank), cmp.Compare(a.Suit, b.Suit)) > 0
}
