package game

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/yoru0/capsa/internal/combo"
	"github.com/yoru0/capsa/internal/design"
)

func chooseMove(g *Game) (Move, bool) {
	for {
		if g.comboToBeat.Type == combo.None {
			fmt.Println("Choose your cards to play (can't skip this turn).")
		} else {
			fmt.Println("Choose your cards to play or press `Enter` to skip.")
		}
		fmt.Print("> ")

		line, _ := design.Input.ReadString('\n')
		p := g.currentPlayer()
		picks, err := parsePicks(strings.Fields(line), len(p.Hand))
		if err != nil {
			fmt.Println(err)
			fmt.Printf("Please enter valid numbers between 1 and %d.\n\n", len(p.Hand))
			continue
		}

		if len(picks) == 0 {
			if err := g.Skip(); err != nil {
				fmt.Printf("You can't skip this turn.\n\n")
				continue
			}
			return Move{}, true
		}

		toBeat := g.comboToBeat
		m, err := g.Play(picks)
		switch {
		case errors.Is(err, ErrNotACombo):
			fmt.Printf("Not a playable combo.\n\n")
			continue
		case errors.Is(err, ErrTooWeak):
			errorNeedStrongerCards(toBeat)
			fmt.Println()
			continue
		}
		return m, false
	}
}

func parsePicks(parts []string, handSize int) ([]int, error) {
	var picks []int
	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil || num < 1 || num > handSize {
			return nil, fmt.Errorf("Invalid input: %s", part)
		}
		if slices.Contains(picks, num-1) {
			return nil, fmt.Errorf("Duplicate pick: %d", num)
		}
		picks = append(picks, num-1)
	}
	return picks, nil
}

func errorNeedStrongerCards(toBeat combo.Combo) {
	switch len(toBeat.Cards) {
	case 1, 2, 3:
		fmt.Printf("Need a `%s` with power higher than ", toBeat.Type)
	case 5:
		fmt.Printf("Need a combo stronger than `%s` or cards higher than ", toBeat.Type)
	default:
		return
	}
	for _, c := range toBeat.Cards {
		design.PrintIndividualCardWithColor(c)
	}
	fmt.Println()
}
