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

func (u *ui) passTo(name string) error {
	u.clearScreen()
	fmt.Fprintf(u.out, "Pass to %s. Press Enter when ready...", name)
	if _, err := u.readLine(); err != nil {
		return err
	}
	u.clearScreen()
	return nil
}

func (u *ui) pressEnterToContinue() error {
	fmt.Fprintln(u.out, "Press Enter to continue...")
	_, err := u.readLine()
	return err
}

func (u *ui) readLine() (string, error) {
	line, err := u.in.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return line, nil
}
