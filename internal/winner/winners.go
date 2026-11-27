package winner

import "fmt"

type Winner []string

func (w *Winner) AppendWinner(name string) {
	*w = append(*w, name)
}

func (w Winner) ShowWinners(players []string) {
	fmt.Println("──────────────────────────────────────────────────────────────────────────────────────────────────")
	fmt.Println("Winners:")
	for i, name := range w {
		fmt.Printf("%d. %s\n", i+1, name)
	}
	fmt.Printf("%d. %s\n", len(w)+1, w.lastPlace(players))
	fmt.Printf("──────────────────────────────────────────────────────────────────────────────────────────────────\n\n")
}

func (w Winner) lastPlace(players []string) string {
	won := make(map[string]bool, len(w))
	for _, name := range w {
		won[name] = true
	}
	for _, name := range players {
		if !won[name] {
			return name
		}
	}
	return ""
}
