package game

import (
	"fmt"

	"github.com/yoru0/capsa/internal/design"
	"github.com/yoru0/capsa/internal/player"
)

func StartGame() {
	g := NewGame(4)
	design.PressEnterToContinue()
	var skipped player.SkipedPlayerName

	for !g.Over() {
		p := g.Current()
		design.PassTo(p.Name)
		detailBar(*g, skipped)
		fmt.Printf("%s [%d] ~\n", p.Name, len(p.Hand))
		p.ShowPlayerHand()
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
	g.Winners.ShowWinners(g.Players.Names())
}

func detailBar(g Game, sp player.SkipedPlayerName) {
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
		g.PlayHistory.ShowHistory()
	}

	fmt.Printf("──────────────────────────────────────────────────────────────────────────────────────────────────\n\n")
}
