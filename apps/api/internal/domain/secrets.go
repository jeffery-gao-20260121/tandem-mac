package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"strings"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func Random(length int) string {
	return draw(alphabet, length)
}

func draw(symbols string, length int) string {
	limit := 256 - 256%len(symbols)
	out := make([]byte, 0, length)
	buffer := make([]byte, length)
	for len(out) < length {
		_, _ = rand.Read(buffer)
		for _, b := range buffer {
			if int(b) < limit && len(out) < length {
				out = append(out, symbols[int(b)%len(symbols)])
			}
		}
	}
	return string(out)
}

func Digest(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

func Hint(secret string) string {
	return secret[len(secret)-4:]
}

func base62(value string) bool {
	for _, r := range value {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}
