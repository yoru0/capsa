package room

import "crypto/rand"

const (
	codeLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	codeLength  = 4
)

func randomCode() string {
	limit := 256 - 256%len(codeLetters)
	code := make([]byte, 0, codeLength)
	b := make([]byte, 1)
	for len(code) < codeLength {
		rand.Read(b)
		if n := int(b[0]); n < limit {
			code = append(code, codeLetters[n%len(codeLetters)])
		}
	}
	return string(code)
}
