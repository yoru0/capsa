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
