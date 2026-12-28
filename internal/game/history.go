package game

import "github.com/yoru0/capsa/internal/deck"

type Record struct {
	Seat  int
	Cards deck.Deck
}

type History []Record
