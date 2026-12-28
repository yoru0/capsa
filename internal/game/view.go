package game

import (
	"slices"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
)

type View struct {
	Seat        int
	Hand        deck.Deck
	Players     []PlayerView
	Current     int
	Round       int
	ComboToBeat combo.Combo
	History     History
	LastPlay    Record
	Standings   []int
	Over        bool
}

type PlayerView struct {
	Name    string
	Cards   int
	Skipped bool
	Threes  deck.Deck
}

func (g *Game) View(seat int) View {
	v := View{
		Seat:        seat,
		Hand:        slices.Clone(g.players[seat].Hand),
		Players:     g.playerViews(),
		Current:     g.current,
		Round:       g.round,
		ComboToBeat: g.ComboToBeat(),
		History:     g.History(),
		LastPlay:    Record{Seat: g.lastPlay.Seat, Cards: slices.Clone(g.lastPlay.Cards)},
		Standings:   g.Standings(),
		Over:        g.Over(),
	}
	if v.Over {
		v.Current = -1
	}
	return v
}

func (g *Game) playerViews() []PlayerView {
	views := make([]PlayerView, len(g.players))
	for i, p := range g.players {
		views[i] = PlayerView{
			Name:    p.Name,
			Cards:   len(p.Hand),
			Skipped: g.skipped[i],
			Threes:  slices.Clone(g.threes[i]),
		}
	}
	return views
}
