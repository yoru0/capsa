package design

import (
	"bufio"
	"fmt"
	"os"

	"github.com/yoru0/capsa/internal/deck"
)

var Input = bufio.NewReader(os.Stdin)

func PrintPlayersHandWithColor(card deck.Card, i int) {
	colorCode := ""

	switch card.Suit {
	case 0, 2:
		colorCode = "\033[31m" // red
	case 1, 3:
		colorCode = "\033[36m" // cyan
	}
	reset := "\033[0m" // reset

	fmt.Printf("%d: %s%-3s%s  ", i+1, colorCode, card.Rank.String()+card.Suit.String(), reset)
}

func PrintIndividualCardWithColor(card deck.Card) {
	colorCode := ""

	switch card.Suit {
	case 0, 2:
		colorCode = "\033[31m" // red
	case 1, 3:
		colorCode = "\033[36m" // cyan
	}
	reset := "\033[0m" // reset

	fmt.Printf("%s%s%s ", colorCode, card.Rank.String()+card.Suit.String(), reset)
}

func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}

func PassTo(name string) {
	ClearScreen()
	fmt.Printf("Pass to %s. Press Enter when ready...", name)
	_, _ = Input.ReadString('\n')
	ClearScreen()
}

func PressEnterToContinue() {
	fmt.Println("Press Enter to continue...")
	_, _ = Input.ReadString('\n')
}
