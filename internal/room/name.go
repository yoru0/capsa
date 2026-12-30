package room

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxNameLength = 20

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	length := utf8.RuneCountInString(name)
	if !utf8.ValidString(name) || length < 1 || length > maxNameLength {
		return "", ErrInvalidName
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return "", ErrInvalidName
		}
	}
	return name, nil
}
