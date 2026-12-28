package game

import (
	"slices"

	"github.com/yoru0/capsa/internal/deck"
)

type Record struct {
	Seat  int
	Cards deck.Deck
}

type History []Record

func (r Record) clone() Record {
	r.Cards = slices.Clone(r.Cards)
	return r
}

func (h History) clone() History {
	h = slices.Clone(h)
	for i := range h {
		h[i] = h[i].clone()
	}
	return h
}
