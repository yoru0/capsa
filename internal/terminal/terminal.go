package terminal

import (
	"bufio"
	"fmt"
	"io"
	"time"
)

type ui struct {
	in   *bufio.Reader
	out  io.Writer
	tick time.Duration
}

func Run(in io.Reader, out io.Writer) {
	u := &ui{in: bufio.NewReader(in), out: out, tick: time.Second}
	u.menu()
}

func (u *ui) clearScreen() {
	fmt.Fprint(u.out, "\033[H\033[2J")
}

func (u *ui) passTo(name string) {
	u.clearScreen()
	fmt.Fprintf(u.out, "Pass to %s. Press Enter when ready...", name)
	_, _ = u.in.ReadString('\n')
	u.clearScreen()
}

func (u *ui) pressEnterToContinue() {
	fmt.Fprintln(u.out, "Press Enter to continue...")
	_, _ = u.in.ReadString('\n')
}
