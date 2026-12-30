package room

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

var badNames = []struct {
	name  string
	input string
}{
	{"empty", ""},
	{"only spaces", "   "},
	{"too long", strings.Repeat("a", 21)},
	{"line break", "An\na"},
	{"not text", "An\xffa"},
}

func TestCreatorTakesTheFirstSeat(t *testing.T) {
	rs := NewRooms()
	code, token := mustCreate(t, rs, "Ana")
	if token == "" {
		t.Error("token is empty")
	}
	s := mustState(t, mustFind(t, rs, code), token)
	if s.Code != code || s.Seat != 0 {
		t.Errorf("code, seat = %q, %d, want %q, 0", s.Code, s.Seat, code)
	}
	assertNames(t, s, "Ana")
}

func TestCodeIsFourCapitalLetters(t *testing.T) {
	rs := NewRooms()
	format := regexp.MustCompile(`^[A-Z]{4}$`)
	seen := make(map[rune]bool)
	for range 500 {
		code, _ := mustCreate(t, rs, "Ana")
		if !format.MatchString(code) {
			t.Fatalf("code = %q, want 4 capital letters", code)
		}
		for _, letter := range code {
			seen[letter] = true
		}
	}
	if len(seen) != 26 {
		t.Errorf("500 codes use %d different letters, want all 26", len(seen))
	}
}

func TestCodeInUseIsDrawnAgain(t *testing.T) {
	rs := NewRooms()
	drawCodes(rs, "KTRW", "KTRW", "BCDF")
	anaCode, ana := mustCreate(t, rs, "Ana")
	budiCode, budi := mustCreate(t, rs, "Budi")
	if anaCode != "KTRW" || budiCode != "BCDF" {
		t.Errorf("codes = %q, %q, want KTRW, BCDF", anaCode, budiCode)
	}
	assertNames(t, mustState(t, mustFind(t, rs, "KTRW"), ana), "Ana")
	assertNames(t, mustState(t, mustFind(t, rs, "BCDF"), budi), "Budi")
}

func TestCreateTrimsTheName(t *testing.T) {
	rs := NewRooms()
	code, token := mustCreate(t, rs, "  Budi  ")
	assertNames(t, mustState(t, mustFind(t, rs, code), token), "Budi")
}

func TestCreateRefusesNamesThatAreNotAllowed(t *testing.T) {
	for _, tt := range badNames {
		t.Run(tt.name, func(t *testing.T) {
			rs := NewRooms()
			code, token, err := rs.Create(tt.input)
			if !errors.Is(err, ErrInvalidName) {
				t.Errorf("Create(%q) = %v, want ErrInvalidName", tt.input, err)
			}
			if code != "" || token != "" || len(rs.rooms) != 0 {
				t.Errorf("code, token, rooms = %q, %q, %d, want none", code, token, len(rs.rooms))
			}
		})
	}
}

func TestFindUnknownCode(t *testing.T) {
	rs := NewRooms()
	drawCodes(rs, "KTRW")
	mustCreate(t, rs, "Ana")
	if _, err := rs.Find("BCDF"); !errors.Is(err, ErrRoomNotFound) {
		t.Errorf("Find() = %v, want ErrRoomNotFound", err)
	}
}

func TestFindLowerCaseCode(t *testing.T) {
	rs := NewRooms()
	drawCodes(rs, "KTRW")
	_, ana := mustCreate(t, rs, "Ana")
	assertNames(t, mustState(t, mustFind(t, rs, "ktrw"), ana), "Ana")
}

func TestStateRefusesUnknownToken(t *testing.T) {
	rs := NewRooms()
	code, _ := mustCreate(t, rs, "Ana")
	if _, err := mustFind(t, rs, code).State("nope"); !errors.Is(err, ErrUnknownToken) {
		t.Errorf("State() = %v, want ErrUnknownToken", err)
	}
}

func TestChangingAStateLeavesTheRoomUnaffected(t *testing.T) {
	rs := NewRooms()
	code, token := mustCreate(t, rs, "Ana")
	r := mustFind(t, rs, code)
	s := mustState(t, r, token)
	if len(s.Players) != 1 {
		t.Fatalf("players = %d, want 1", len(s.Players))
	}
	s.Players[0].Name = "Eve"
	assertNames(t, mustState(t, r, token), "Ana")
}
