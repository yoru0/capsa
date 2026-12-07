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
	threes      []deck.Deck
	finished    []string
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

func (g *Game) Over() bool {
	return g.activePlayers() <= 1
}

func (g *Game) currentPlayer() *player.Player {
	return &g.players[g.current]
}

func (g *Game) activePlayers() int {
	return len(g.players) - len(g.finished)
}

func (g *Game) skips() int {
	n := 0
	for _, s := range g.skipped {
		if s {
			n++
		}
	}
	return n
}

func (g *Game) advance() {
	g.current = (g.current + 1) % len(g.players)
}

func (g *Game) setCurrent(name string) {
	for i := range g.players {
		if g.players[i].Name == name {
			g.current = i
			return
		}
	}
}
