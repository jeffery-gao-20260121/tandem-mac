package domain

import (
	"fmt"
	"maps"
	"regexp"
	"strings"
	"sync"
)

const (
	email       = "email"
	emailLength = 320
)

type Exclusions []map[string]string

var patterns sync.Map

func CheckExclusion(selector map[string]string) error {
	if len(selector) == 0 {
		return Invalid("An exclusion needs at least one label or email")
	}
	for key, pattern := range selector {
		length := emailLength
		if key != email {
			label, found := Catalog.Label(key)
			if !found {
				return Invalid(fmt.Sprintf("%q is neither a label nor email", key))
			}
			length = label.Length
		}
		if err := checkPattern(key, pattern, length); err != nil {
			return err
		}
	}
	return nil
}

func (e Exclusions) For(address string) Exclusions {
	applicable := Exclusions{}
	for _, exclusion := range e {
		if pattern, keyed := exclusion[email]; keyed && !like(pattern, address) {
			continue
		}
		rest := maps.Clone(exclusion)
		delete(rest, email)
		applicable = append(applicable, rest)
	}
	return applicable
}

func (e Exclusions) Match(labels map[string]string) bool {
	for _, exclusion := range e {
		if covers(exclusion, labels) {
			return true
		}
	}
	return false
}

func (e Exclusions) Everything() bool {
	return e.Match(nil)
}

func covers(selector, labels map[string]string) bool {
	for key, pattern := range selector {
		value, found := labels[key]
		if !found || !like(pattern, value) {
			return false
		}
	}
	return true
}

func like(pattern, value string) bool {
	compiled, found := patterns.Load(pattern)
	if !found {
		parts := strings.Split(pattern, "*")
		for index, part := range parts {
			parts[index] = regexp.QuoteMeta(part)
		}
		compiled, _ = patterns.LoadOrStore(pattern, regexp.MustCompile(`(?is)^`+strings.Join(parts, ".*")+`$`))
	}
	return compiled.(*regexp.Regexp).MatchString(value)
}
