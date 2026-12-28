package terminal

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (u *ui) menu() {
	for {
		fmt.Fprintln(u.out, "十三")
		fmt.Fprintln(u.out, "1. New Game")
		fmt.Fprintln(u.out, "2. Exit")
		fmt.Fprint(u.out, ">> ")

		line, err := u.readLine()
		if err != nil {
			return
		}

		input, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			fmt.Fprintln(u.out, "Invalid input. Please enter a number.")
			continue
		}

		switch input {
		case 1:
			u.loadingBar("Starting game", 4)
			if err := u.play(); err != nil {
				fmt.Fprintln(u.out, "\nInput closed. Game ended.")
				return
			}
			continue
		case 2:
			u.loadingBar("Exiting.", 2)
			return
		default:
			fmt.Fprintln(u.out, "Invalid input. Please enter 1 or 2.")
		}

		fmt.Fprintln(u.out)
	}
}

func (u *ui) loadingBar(message string, ticks int) {
	fmt.Fprintln(u.out)
	fmt.Fprint(u.out, message)
	for range ticks {
		fmt.Fprint(u.out, ".")
		time.Sleep(u.tick)
	}
	fmt.Fprintf(u.out, "\n\n")
}
