package domain

import "testing"

func TestLike(t *testing.T) {
	cases := []struct {
		pattern, value string
		want           bool
	}{
		{"github.com/acme/*", "github.com/acme/secret", true},
		{"github.com/acme/*", "github.com/other/secret", false},
		{"*@example.com", "Ann@Example.com", true},
		{"secret", "secret-notes", false},
		{"*secret*", "my-secret-notes", true},
		{"a_b%", "axbx", false},
		{"a_b%", "a_b%", true},
		{"*", "", true},
	}
	for _, c := range cases {
		if got := like(c.pattern, c.value); got != c.want {
			t.Errorf("like(%q, %q) = %v, want %v", c.pattern, c.value, got, c.want)
		}
	}
}

func TestExclusions(t *testing.T) {
	exclusions := Exclusions{
		{"repository": "github.com/acme/secret"},
		{"email": "*@board.example.com"},
		{"email": "ann@example.com", "folder": "private-*"},
	}
	ann := exclusions.For("ann@example.com")
	if len(ann) != 2 || ann.Everything() {
		t.Fatalf("ann gets %v", ann)
	}
	if !ann.Match(map[string]string{"folder": "private-notes"}) || ann.Match(map[string]string{"folder": "work"}) {
		t.Error("the folder exclusion applies to ann only for private folders")
	}
	if !ann.Match(map[string]string{"repository": "github.com/acme/secret", "folder": "work"}) {
		t.Error("the repository exclusion applies to everyone")
	}
	if ann.Match(map[string]string{}) {
		t.Error("an exclusion does not match when its label is missing")
	}
	if !exclusions.For("chair@board.example.com").Everything() {
		t.Error("an email-only exclusion excludes everything of the member")
	}
	if exclusions.For("bob@example.com").Match(map[string]string{"folder": "private-notes"}) {
		t.Error("the folder exclusion of ann does not apply to bob")
	}
}

func TestCheckExclusion(t *testing.T) {
	for _, selector := range []map[string]string{{}, {"unknown": "x"}, {"folder": ""}, {"email": ""}} {
		if CheckExclusion(selector) == nil {
			t.Errorf("CheckExclusion(%v) passed", selector)
		}
	}
	for _, selector := range []map[string]string{{"repository": "github.com/acme/*"}, {"project": "x"}, {"email": "*@example.com", "folder": "y"}} {
		if err := CheckExclusion(selector); err != nil {
			t.Errorf("CheckExclusion(%v) = %v", selector, err)
		}
	}
}
