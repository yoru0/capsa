package room

import (
	"slices"
	"testing"
)

func mustCreate(t *testing.T, rs *Rooms, name string) (code, token string) {
	t.Helper()
	code, token, err := rs.Create(name)
	if err != nil {
		t.Fatalf("Create(%q) = %v", name, err)
	}
	return code, token
}

func mustFind(t *testing.T, rs *Rooms, code string) *Room {
	t.Helper()
	r, err := rs.Find(code)
	if err != nil {
		t.Fatalf("Find(%q) = %v", code, err)
	}
	return r
}

func mustState(t *testing.T, r *Room, token string) State {
	t.Helper()
	s, err := r.State(token)
	if err != nil {
		t.Fatalf("State() = %v", err)
	}
	return s
}

func assertNames(t *testing.T, s State, want ...string) {
	t.Helper()
	var got []string
	for _, p := range s.Players {
		got = append(got, p.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("players = %q, want %q", got, want)
	}
}

func drawCodes(rs *Rooms, codes ...string) {
	rs.newCode = func() string {
		code := codes[0]
		codes = codes[1:]
		return code
	}
}

func mustJoin(t *testing.T, rs *Rooms, code, name string) (token string) {
	t.Helper()
	token, err := rs.Join(code, name)
	if err != nil {
		t.Fatalf("Join(%q, %q) = %v", code, name, err)
	}
	return token
}

func mustConnect(t *testing.T, r *Room, token string) (changes <-chan struct{}, disconnect func()) {
	t.Helper()
	changes, disconnect, err := r.Connect(token)
	if err != nil {
		t.Fatalf("Connect() = %v", err)
	}
	return changes, disconnect
}

func openRoom(t *testing.T, names ...string) (rs *Rooms, r *Room, tokens []string) {
	t.Helper()
	rs = NewRooms()
	code, token := mustCreate(t, rs, names[0])
	tokens = append(tokens, token)
	for _, name := range names[1:] {
		tokens = append(tokens, mustJoin(t, rs, code, name))
	}
	return rs, mustFind(t, rs, code), tokens
}

func readSignal(changes <-chan struct{}) string {
	select {
	case _, open := <-changes:
		if !open {
			return "ended"
		}
		return "changed"
	default:
		return "nothing"
	}
}

func assertSignal(t *testing.T, who string, changes <-chan struct{}, want string) {
	t.Helper()
	if got := readSignal(changes); got != want {
		t.Errorf("%s was told %q, want %q", who, got, want)
	}
}

func assertConnected(t *testing.T, s State, want ...bool) {
	t.Helper()
	var got []bool
	for _, p := range s.Players {
		got = append(got, p.Connected)
	}
	if !slices.Equal(got, want) {
		t.Errorf("connected = %v, want %v", got, want)
	}
}

func assertHost(t *testing.T, r *Room, token string, want int) {
	t.Helper()
	if got := mustState(t, r, token).Host; got != want {
		t.Errorf("host = %d, want %d", got, want)
	}
}
