package menu

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yoru0/capsa/internal/design"
	"github.com/yoru0/capsa/internal/game"
)

func MainMenu() {
	runMenu(design.Input, os.Stdout)
}

func runMenu(in *bufio.Reader, out io.Writer) {
	for {
		fmt.Fprintln(out, "十三")
		fmt.Fprintln(out, "1. New Game")
		fmt.Fprintln(out, "2. Exit")
		fmt.Fprint(out, ">> ")

		line, err := in.ReadString('\n')
		if err != nil && line == "" {
			return
		}

		input, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			fmt.Fprintln(out, "Invalid input. Please enter a number.")
			continue
		}

		switch input {
		case 1:
			loadingBar(out, "Starting game", 4)
			game.StartGame()
			continue
		case 2:
			loadingBar(out, "Exiting.", 2)
			return
		default:
			fmt.Fprintln(out, "Invalid input. Please enter 1 or 2.")
		}

		fmt.Fprintln(out)
	}
}

func loadingBar(out io.Writer, message string, seconds int) {
	fmt.Fprintln(out)
	fmt.Fprint(out, message)
	for i := 0; i < seconds; i++ {
		fmt.Fprint(out, ".")
		time.Sleep(1 * time.Second)
	}
	fmt.Fprintf(out, "\n\n")
}
