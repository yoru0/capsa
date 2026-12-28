package game

import (
	"errors"
	"slices"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
)

var (
	ErrGameOver    = errors.New("the game is over")
	ErrNotYourTurn = errors.New("it is not your turn")
	ErrInvalidPick = errors.New("invalid pick")
	ErrNotACombo   = errors.New("not a playable combo")
	ErrCannotSkip  = errors.New("the round leader cannot skip")
	ErrTooWeak     = errors.New("combo does not beat the combo to beat")
)

type Move struct {
	Combo    combo.Combo
	WentOut  bool
	Position int
}

func (g *Game) Play(seat int, picks []int) (Move, error) {
	if g.Over() {
		return Move{}, ErrGameOver
	}
	if seat != g.current {
		return Move{}, ErrNotYourTurn
	}
	p := g.currentPlayer()
	if !validPicks(picks, len(p.Hand)) {
		return Move{}, ErrInvalidPick
	}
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
	g.lastPlay = Record{Seat: g.current, Cards: played.Cards}
	g.history = append(g.history, g.lastPlay)

	m := Move{Combo: played}
	m.Combo.Cards = slices.Clone(played.Cards)
	if len(p.Hand) == 0 {
		g.finished = append(g.finished, g.current)
		g.startNewRound()
		m.WentOut = true
		m.Position = len(g.finished)
	}
	g.endTurn()
	return m, nil
}

func (g *Game) Skip(seat int) error {
	if g.Over() {
		return ErrGameOver
	}
	if seat != g.current {
		return ErrNotYourTurn
	}
	if g.comboToBeat.Type == combo.None {
		return ErrCannotSkip
	}
	g.skipped[g.current] = true
	g.endTurn()
	return nil
}

func validPicks(picks []int, handSize int) bool {
	for i, pick := range picks {
		if pick < 0 || pick >= handSize || slices.Contains(picks[:i], pick) {
			return false
		}
	}
	return true
}

func (g *Game) endTurn() {
	if g.Over() {
		return
	}
	g.advance()
	if g.skips() >= g.activePlayers()-1 {
		leader := g.history[len(g.history)-1].Seat
		g.startNewRound()
		g.current = leader
	}
	for g.skipped[g.current] || len(g.currentPlayer().Hand) == 0 {
		g.advance()
	}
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

func (g *Game) startNewRound() {
	g.round++
	g.skipped = make([]bool, len(g.players))
	g.comboToBeat = combo.Combo{}
	g.history = nil
}
