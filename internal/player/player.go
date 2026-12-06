package player

import (
	"fmt"

	"github.com/yoru0/capsa/internal/deck"
)

type Player struct {
	Name string
	Hand deck.Deck
	Skip bool
}

type Players []Player

func Deal(n int) Players {
	d := deck.NewDeck()
	d.Shuffle()
	hands := d.Deal(n)

	players := make(Players, n)
	for i, h := range hands {
		h.SortByRank()
		players[i] = Player{Name: fmt.Sprintf("Player %d", i+1), Hand: h}
	}
	return players
}

func (p Players) Names() []string {
	names := make([]string, len(p))
	for i := range p {
		names[i] = p[i].Name
	}
	return names
}
