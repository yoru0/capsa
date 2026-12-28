package main

import (
	"os"

	"github.com/yoru0/capsa/internal/terminal"
)

func main() {
	terminal.Run(os.Stdin, os.Stdout)
}
