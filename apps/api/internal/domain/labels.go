package domain

import (
	"fmt"
	"unicode/utf8"
)

func Keep(labels map[string]any) map[string]string {
	kept := map[string]string{}
	for key, value := range labels {
		if text, ok := value.(string); ok {
			if _, declared := Catalog.Label(key); declared {
				kept[key] = text
			}
		}
	}
	return kept
}

func CheckSelector(selector map[string]string) error {
	if len(selector) == 0 {
		return Invalid("A rule needs at least one label")
	}
	for key, pattern := range selector {
		label, found := Catalog.Label(key)
		if !found || !label.Rules {
			return Invalid(fmt.Sprintf("%q is not a label that rules can use", key))
		}
		if err := checkPattern(key, pattern, label.Length); err != nil {
			return err
		}
	}
	return nil
}

func checkPattern(key, pattern string, length int) error {
	if pattern == "" || utf8.RuneCountInString(pattern) > length {
		return Invalid(fmt.Sprintf("The pattern of %s must have 1 to %d characters", key, length))
	}
	return nil
}
