package player

import (
	"fmt"

	"github.com/yoru0/capsa/internal/deck"
)

const handSize = 13

type Player struct {
	Name string
	Hand deck.Deck
}

type Players []Player

func Deal(n int) Players {
	d := deck.NewDeck()
	d.Shuffle()
	hands := d.Deal(n, handSize)

	players := make(Players, n)
	for i, h := range hands {
		h.SortByRank()
		players[i] = Player{Name: fmt.Sprintf("Player %d", i+1), Hand: h}
	}
	return players
}
