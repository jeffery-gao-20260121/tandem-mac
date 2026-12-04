package domain

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

const (
	TypeBool     = "bool"
	TypeInteger  = "integer"
	TypeNumber   = "number"
	TypeString   = "string"
	TypeEnum     = "enum"
	TypeTimezone = "timezone"
	TypeVersion  = "version"
)

const (
	CategoryPlugin  = "plugin"
	CategoryReports = "reports"
)

type Setting struct {
	Key       string
	Category  string
	Type      string
	Default   any
	Minimum   *float64
	Maximum   *float64
	Exclusive bool
	Options   []string
	Pattern   *regexp.Regexp
	Nodes     []string
}

type Node struct {
	Type string
	ID   *int64
}

type Value struct {
	Node  Node
	Key   string
	Value json.RawMessage
}

type Resolved struct {
	Value  json.RawMessage
	Source *Node
}

func (s Setting) Check(value any) error {
	valid := false
	switch s.Type {
	case TypeBool:
		_, valid = value.(bool)
	case TypeInteger, TypeNumber:
		number, ok := value.(float64)
		valid = ok && (s.Type == TypeNumber || number == math.Trunc(number)) &&
			(s.Minimum == nil || number > *s.Minimum || !s.Exclusive && number == *s.Minimum) &&
			(s.Maximum == nil || number <= *s.Maximum)
	case TypeString, TypeEnum, TypeTimezone, TypeVersion:
		text, ok := value.(string)
		valid = ok && (s.Type != TypeEnum || slices.Contains(s.Options, text)) &&
			(s.Type != TypeTimezone || ValidTimezone(text)) &&
			(s.Pattern == nil || s.Pattern.MatchString(text))
	}
	if !valid {
		return Invalid(fmt.Sprintf("%s must be %s", s.Key, s.describe()))
	}
	return nil
}

func (s Setting) describe() string {
	var parts []string
	switch s.Type {
	case TypeBool:
		return "true or false"
	case TypeEnum:
		return "one of " + strings.Join(s.Options, ", ")
	case TypeTimezone:
		return "an IANA time zone such as Asia/Shanghai"
	case TypeVersion:
		return "a version such as 0.1.0"
	case TypeInteger:
		parts = append(parts, "an integer")
	default:
		parts = append(parts, "a "+s.Type)
	}
	if s.Minimum != nil {
		relation := "at least"
		if s.Exclusive {
			relation = "above"
		}
		parts = append(parts, fmt.Sprintf("%s %g", relation, *s.Minimum))
	}
	if s.Maximum != nil {
		parts = append(parts, fmt.Sprintf("at most %g", *s.Maximum))
	}
	return strings.Join(parts, ", ")
}

func (s Setting) Settable(node string) bool {
	return slices.Contains(s.Nodes, node)
}

func Effective(values []Value, chain []Node) map[string]Resolved {
	resolved := make(map[string]Resolved, len(Catalog.Settings))
	for _, setting := range Catalog.Settings {
		encoded, _ := json.Marshal(setting.Default)
		resolved[setting.Key] = Resolved{Value: encoded}
		for _, node := range chain {
			if !setting.Settable(node.Type) {
				continue
			}
			index := slices.IndexFunc(values, func(v Value) bool { return v.Key == setting.Key && v.Node.Equal(node) })
			if index >= 0 {
				resolved[setting.Key] = Resolved{Value: values[index].Value, Source: &node}
				break
			}
		}
	}
	return resolved
}

func (n Node) Equal(other Node) bool {
	return n.Type == other.Type && (n.ID == nil) == (other.ID == nil) && (n.ID == nil || *n.ID == *other.ID)
}

func Chain(project *int64, path string) []Node {
	var chain []Node
	if project != nil {
		chain = append(chain, Node{Type: ScopeProject, ID: project})
	}
	ids := Lineage(path)
	for i := len(ids) - 1; i >= 0; i-- {
		chain = append(chain, Node{Type: ScopeUnit, ID: &ids[i]})
	}
	return append(chain, Node{Type: ScopeOrganization})
}
