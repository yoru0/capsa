package game

import (
	"fmt"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/player"
	"github.com/yoru0/capsa/internal/winner"
)

type Game struct {
	Players       player.Players
	CurrIndex     int
	Round         int
	PlayerSkipped int
	ComboPlayed   combo.Combo
	ComboToBeat   combo.Combo
	PlayHistory   History
	Winners       winner.Winner
	Threes        []deck.Deck
}

func NewGame(numPlayers int) *Game {
	return NewGameWithPlayers(player.NewPlayers(numPlayers))
}

func NewGameWithPlayers(p player.Players) *Game {
	first := p.WhoPlaysFirst()
	threes := p.DiscardThrees()
	return &Game{
		Players:     p,
		Threes:      threes,
		CurrIndex:   first,
		Round:       1,
		ComboPlayed: combo.Combo{Type: combo.None},
		ComboToBeat: combo.Combo{Type: combo.None},
	}
}

func (g *Game) Current() *player.Player {
	return &g.Players[g.CurrIndex]
}

func (g *Game) activePlayers() int {
	return len(g.Players) - len(g.Winners)
}

func (g *Game) Over() bool {
	return g.activePlayers() <= 1
}

func (g *Game) ResetPlayerSkips() {
	for i := range g.Players {
		g.Players[i].Skip = false
	}
	g.PlayerSkipped = 0
}

func (g *Game) ResetLastCombo() {
	g.ComboToBeat.Type = combo.None
}

func (g *Game) NextPlayerTurn() {
	g.CurrIndex = (g.CurrIndex + 1) % len(g.Players)
}

func (g *Game) SetCurrentPlayer(name string) {
	for i := range g.Players {
		if g.Players[i].Name == name {
			g.CurrIndex = i
			return
		}
	}
}

func (g Game) CheckGameDetails(idx int) {
	fmt.Printf("{\n")
	fmt.Printf("  \"Player\": {\n")
	fmt.Printf("    \"Name\": \"%s\",\n", g.Players[idx].Name)
	fmt.Printf("    \"Hand\": %v,\n", g.Players[idx].Hand)
	fmt.Printf("    \"Skip\": %v\n", g.Players[idx].Skip)
	fmt.Printf("  },\n")

	fmt.Printf("  \"CurrIndex\": %d,\n", g.CurrIndex)
	fmt.Printf("  \"Round\": %d,\n", g.Round)
	fmt.Printf("  \"PlayerSkipped\": %d,\n", g.PlayerSkipped)

	fmt.Printf("  \"ComboPlayed\": {\n")
	fmt.Printf("    \"Type\": \"%v\",\n", g.ComboPlayed.Type)
	fmt.Printf("    \"Cards\": %v,\n", g.ComboPlayed.Cards)
	fmt.Printf("    \"Power\": %v\n", g.ComboPlayed.Power)
	fmt.Printf("  },\n")

	fmt.Printf("  \"ComboToBeat\": {\n")
	fmt.Printf("    \"Type\": \"%v\",\n", g.ComboToBeat.Type)
	fmt.Printf("    \"Cards\": %v,\n", g.ComboToBeat.Cards)
	fmt.Printf("    \"Power\": %v\n", g.ComboToBeat.Power)
	fmt.Printf("  },\n")

	fmt.Printf("  \"PlayHistory\": %v\n", g.PlayHistory)
	fmt.Printf("}\n")
}
