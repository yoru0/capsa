package game

import (
	"fmt"
	"slices"

	"github.com/yoru0/capsa/internal/deck"
	"github.com/yoru0/capsa/internal/design"
	"github.com/yoru0/capsa/internal/player"
)

func StartGame() {
	g := NewGame(4)
	printThrees(g.Players, g.Threes)
	design.PressEnterToContinue()
	var skipped []string

	for !g.Over() {
		p := g.Current()
		design.PassTo(p.Name)
		detailBar(*g, skipped)
		fmt.Printf("%s [%d] ~\n", p.Name, len(p.Hand))
		printHand(p.Hand)
		name := p.Name

		m, didSkip := chooseMove(g)
		if didSkip {
			skipped = append(skipped, name)
			fmt.Printf("You skipped.\n\n")
		} else {
			fmt.Print("You played: ")
			for _, c := range m.Combo.Cards {
				design.PrintIndividualCardWithColor(c)
			}
			fmt.Printf("[%s]\n\n", m.Combo.Type)
		}

		if m.WentOut {
			fmt.Printf("You win! Position: %d\n\n", m.Position)
		}

		design.PressEnterToContinue()

		if didSkip && g.PlayerSkipped == 0 {
			skipped = nil
		}
	}
	printStandings(g.Standings())
}

func printThrees(players player.Players, threes []deck.Deck) {
	fmt.Println("Threes in hand ~")
	for i, t := range threes {
		if len(t) == 0 {
			continue
		}
		marker := "    "
		if slices.Contains(t, player.ThreeOfSpades) {
			marker = "->  "
		}
		fmt.Printf("%s%s -- ", marker, players[i].Name)
		for _, c := range t {
			design.PrintIndividualCardWithColor(c)
		}
		fmt.Println()
	}
	fmt.Println()
}

func printHand(h deck.Deck) {
	for i, c := range h {
		design.PrintPlayersHandWithColor(c, i)
	}
	fmt.Println()
}

func detailBar(g Game, sp []string) {
	fmt.Println("──────────────────────────────────────────────────────────────────────────────────────────────────")
	fmt.Printf("Round: %-15d Skips: %d ", g.Round, g.PlayerSkipped)

	if len(sp) > 0 {
		fmt.Print("[")
		for i := range sp {
			if i == len(sp)-1 {
				fmt.Printf("%s]", sp[i])
			} else {
				fmt.Printf("%s, ", sp[i])
			}
		}
	}

	fmt.Println()
	if len(g.PlayHistory) > 0 {
		printHistory(g.PlayHistory)
	}

	fmt.Printf("──────────────────────────────────────────────────────────────────────────────────────────────────\n\n")
}

func printStandings(standings []string) {
	fmt.Println("──────────────────────────────────────────────────────────────────────────────────────────────────")
	fmt.Println("Winners:")
	for i, name := range standings {
		fmt.Printf("%d. %s\n", i+1, name)
	}
	fmt.Printf("──────────────────────────────────────────────────────────────────────────────────────────────────\n\n")
}

func printHistory(h History) {
	fmt.Println("\nHistory:")
	for i, r := range h {
		marker := "    "
		if i == len(h)-1 {
			marker = "->  "
		}
		fmt.Printf("%s%s -- ", marker, r.Player)
		for _, c := range r.Cards {
			design.PrintIndividualCardWithColor(c)
		}
		fmt.Println()
	}
}
