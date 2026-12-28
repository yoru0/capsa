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
	toBeat := g.comboToBeat
	toBeat.Cards = slices.Clone(toBeat.Cards)
	return View{
		Seat:        seat,
		Hand:        slices.Clone(g.players[seat].Hand),
		Players:     g.playerViews(),
		Current:     g.Current(),
		Round:       g.round,
		ComboToBeat: toBeat,
		History:     g.history.clone(),
		LastPlay:    g.lastPlay.clone(),
		Standings:   g.standings(),
		Over:        g.Over(),
	}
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
