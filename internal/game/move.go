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
	p := g.Current()
	var cards deck.Deck
	for _, i := range picks {
		cards = append(cards, p.Hand[i])
	}

	valid, played := combo.CheckCombo(cards)
	if !valid || played.Type == combo.Skip {
		return Move{}, ErrNotACombo
	}
	if g.ComboToBeat.Type != combo.None && !combo.CheckStrongerCombo(g.ComboToBeat, played) {
		return Move{}, ErrTooWeak
	}

	p.RemovePlayedCards(picks)
	g.ComboPlayed = played
	g.ComboToBeat = played
	g.PlayHistory = append(g.PlayHistory, deck.History{CardsPlayed: cards, PlayerName: p.Name})

	m := Move{Combo: played}
	if len(p.Hand) == 0 {
		g.Winners.AppendWinner(p.Name)
		g.startNewRound()
		m.WentOut = true
		m.Position = len(g.Winners)
	}
	g.endTurn()
	return m, nil
}

func (g *Game) Skip() error {
	if g.ComboToBeat.Type == combo.None {
		return ErrCannotSkip
	}
	g.ComboPlayed = combo.Combo{Type: combo.Skip}
	g.Current().Skip = true
	g.PlayerSkipped++
	g.endTurn()
	return nil
}

func (g *Game) Standings() []string {
	return g.Winners.Standings(g.Players.Names())
}

func (g *Game) endTurn() {
	if g.Over() {
		return
	}
	g.NextPlayerTurn()
	if g.PlayerSkipped >= g.activePlayers()-1 {
		leader := g.PlayHistory[len(g.PlayHistory)-1].PlayerName
		g.startNewRound()
		g.SetCurrentPlayer(leader)
	}
	for g.Current().Skip || len(g.Current().Hand) == 0 {
		g.NextPlayerTurn()
	}
}

func (g *Game) startNewRound() {
	g.Round++
	g.ResetPlayerSkips()
	g.ResetLastCombo()
	g.PlayHistory.ResetHistory()
}
