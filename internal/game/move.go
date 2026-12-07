package game

import (
	"errors"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
)

var (
	ErrNotACombo  = errors.New("not a playable combo")
	ErrCannotSkip = errors.New("the round leader cannot skip")
	ErrTooWeak    = errors.New("combo does not beat the combo to beat")
)

type Move struct {
	Combo    combo.Combo
	WentOut  bool
	Position int
}

func (g *Game) Play(picks []int) (Move, error) {
	p := g.currentPlayer()
	var cards deck.Deck
	for _, i := range picks {
		cards = append(cards, p.Hand[i])
	}

	played, ok := combo.New(cards)
	if !ok {
		return Move{}, ErrNotACombo
	}
	if g.comboToBeat.Type != combo.None && !played.Beats(g.comboToBeat) {
		return Move{}, ErrTooWeak
	}

	p.RemoveCards(picks)
	g.comboToBeat = played
	g.history = append(g.history, Record{Player: p.Name, Cards: played.Cards})

	m := Move{Combo: played}
	if len(p.Hand) == 0 {
		g.finished = append(g.finished, p.Name)
		g.startNewRound()
		m.WentOut = true
		m.Position = len(g.finished)
	}
	g.endTurn()
	return m, nil
}

func (g *Game) Skip() error {
	if g.comboToBeat.Type == combo.None {
		return ErrCannotSkip
	}
	g.skipped[g.current] = true
	g.endTurn()
	return nil
}

func (g *Game) endTurn() {
	if g.Over() {
		return
	}
	g.advance()
	if g.Skips() >= g.activePlayers()-1 {
		leader := g.history[len(g.history)-1].Player
		g.startNewRound()
		g.setCurrent(leader)
	}
	for g.skipped[g.current] || len(g.currentPlayer().Hand) == 0 {
		g.advance()
	}
}

func (g *Game) startNewRound() {
	g.round++
	g.skipped = make([]bool, len(g.players))
	g.comboToBeat = combo.Combo{}
	g.history = nil
}
