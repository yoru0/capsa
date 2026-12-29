package player

import "github.com/yoru0/capsa/internal/deck"

const handSize = 13

type Player struct {
	Name string
	Hand deck.Deck
}

type Players []Player

func Deal(names []string) Players {
	d := deck.NewDeck()
	d.Shuffle()
	hands := d.Deal(len(names), handSize)

	players := make(Players, len(names))
	for i, h := range hands {
		h.SortByRank()
		players[i] = Player{Name: names[i], Hand: h}
	}
	return players
}
