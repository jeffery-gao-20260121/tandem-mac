package domain

import (
	"hash/crc32"
	"slices"
	"strings"
	"time"
)

type Level string

const (
	LevelSystem       Level = "system"
	LevelOrganization Level = "organization"
	LevelUser         Level = "user"
)

const MaximumKeyDays = 365

const (
	keyRandom   = 32
	keyChecksum = 6
)

var prefixes = map[Level]string{LevelSystem: "tdm_sys_", LevelOrganization: "tdm_org_", LevelUser: "tdm_usr_"}

type Key struct {
	ID           string
	Level        Level
	Organization string
	Email        string
	Permissions  []string
	Expires      *time.Time
}

func (k Key) Label() string {
	return "key:" + k.ID
}

func (k Key) Holds(permission string) bool {
	return slices.Contains(k.Permissions, permission)
}

func (l Level) Carries(permission Permission) bool {
	switch l {
	case LevelSystem:
		return permission.System()
	case LevelOrganization:
		return permission.Grantable(ScopeOrganization, PrincipalKey)
	case LevelUser:
		return !permission.System() && slices.Contains(permission.Principals, PrincipalKey)
	}
	return false
}

func Mint(level Level) string {
	body := prefixes[level] + Random(keyRandom)
	return body + checksum(body)
}

func IsKey(secret string) bool {
	for _, prefix := range prefixes {
		rest, found := strings.CutPrefix(secret, prefix)
		if !found {
			continue
		}
		if len(rest) != keyRandom+keyChecksum || !base62(rest) {
			return false
		}
		split := len(secret) - keyChecksum
		return checksum(secret[:split]) == secret[split:]
	}
	return false
}

func checksum(body string) string {
	value := crc32.ChecksumIEEE([]byte(body))
	digits := make([]byte, keyChecksum)
	for i := len(digits) - 1; i >= 0; i-- {
		digits[i] = alphabet[value%62]
		value /= 62
	}
	return string(digits)
}
