package domain

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var identifier = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

const (
	attributeLimit  = 50
	attributeKey    = 64
	attributeLength = 256
)

func ValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && strings.Count(email, "@") == 1
}

func ValidID(id string) bool {
	return identifier.MatchString(id)
}

func ValidTimezone(name string) bool {
	if name == "" || name == "Local" {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

func CheckAttributes(attributes map[string]string) error {
	if len(attributes) > attributeLimit {
		return Invalid(fmt.Sprintf("A member has at most %d attributes", attributeLimit))
	}
	for key, value := range attributes {
		if key == "" || utf8.RuneCountInString(key) > attributeKey || utf8.RuneCountInString(value) > attributeLength {
			return Invalid(fmt.Sprintf("Attribute keys have 1 to %d characters and values at most %d", attributeKey, attributeLength))
		}
	}
	return nil
}
