package game

import "github.com/yoru0/capsa/internal/deck"

type Record struct {
	Player string
	Cards  deck.Deck
}

type History []Record
