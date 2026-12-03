package domain

import (
	"strings"
	"time"
	"unicode"
)

const (
	CodeLifetime = 10 * time.Minute
	codeLength   = 8
	codeSymbols  = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"
)

func MintCode() string {
	return draw(codeSymbols, codeLength)
}

func ParseCode(input string) (string, bool) {
	var code strings.Builder
	for _, r := range strings.ToUpper(input) {
		switch {
		case r == '-' || unicode.IsSpace(r):
		case strings.ContainsRune(codeSymbols, r):
			code.WriteRune(r)
		default:
			return "", false
		}
	}
	return code.String(), code.Len() == codeLength
}

func FormatCode(code string) string {
	return code[:codeLength/2] + "-" + code[codeLength/2:]
}
