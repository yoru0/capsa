package game

import (
	"slices"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
)

func (g *Game) Round() int {
	return g.round
}

func (g *Game) Skips() int {
	n := 0
	for _, s := range g.skipped {
		if s {
			n++
		}
	}
	return n
}

func (g *Game) ComboToBeat() combo.Combo {
	c := g.comboToBeat
	c.Cards = slices.Clone(c.Cards)
	return c
}

func (g *Game) History() History {
	h := slices.Clone(g.history)
	for i := range h {
		h[i].Cards = slices.Clone(h[i].Cards)
	}
	return h
}

func (g *Game) Current() player.Player {
	p := *g.currentPlayer()
	p.Hand = slices.Clone(p.Hand)
	return p
}

func (g *Game) Players() []string {
	return g.players.Names()
}

func (g *Game) Threes() []deck.Deck {
	threes := make([]deck.Deck, len(g.threes))
	for i, t := range g.threes {
		threes[i] = slices.Clone(t)
	}
	return threes
}
