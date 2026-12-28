package game

import (
	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
)

type Game struct {
	players     player.Players
	current     int
	round       int
	skipped     []bool
	comboToBeat combo.Combo
	history     History
	lastPlay    Record
	threes      []deck.Deck
	finished    []int
}

func New(p player.Players) *Game {
	first := p.FirstToPlay()
	threes := p.DiscardThrees()
	return &Game{
		players: p,
		threes:  threes,
		current: first,
		round:   1,
		skipped: make([]bool, len(p)),
	}
}

func (g *Game) Current() int {
	if g.Over() {
		return -1
	}
	return g.current
}

func (g *Game) Over() bool {
	return g.activePlayers() <= 1
}

func (g *Game) currentPlayer() *player.Player {
	return &g.players[g.current]
}

func (g *Game) activePlayers() int {
	return len(g.players) - len(g.finished)
}

func (g *Game) advance() {
	g.current = (g.current + 1) % len(g.players)
}
