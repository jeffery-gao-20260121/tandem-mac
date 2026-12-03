package domain

import (
	"strconv"
	"strings"
)

type Unit struct {
	ID     int64
	Parent *int64
	Slug   string
	Name   string
	Kind   string
	Path   string
}

type Tree struct {
	units []Unit
	index map[int64]int
	slugs map[string]int64
}

func NewTree(units []Unit) Tree {
	t := Tree{units: units, index: make(map[int64]int, len(units)), slugs: make(map[string]int64, len(units))}
	for i, unit := range units {
		t.index[unit.ID] = i
	}
	for _, unit := range units {
		t.slugs[t.SlugPath(unit.ID)] = unit.ID
	}
	return t
}

func (t Tree) Units() []Unit {
	return t.units
}

func (t Tree) Unit(id int64) (Unit, bool) {
	i, found := t.index[id]
	if !found {
		return Unit{}, false
	}
	return t.units[i], true
}

func (t Tree) Find(slugPath string) (Unit, bool) {
	id, found := t.slugs[slugPath]
	if !found {
		return Unit{}, false
	}
	return t.Unit(id)
}

func (t Tree) SlugPath(id int64) string {
	unit, found := t.Unit(id)
	if !found {
		return ""
	}
	ids := Lineage(unit.Path)
	parts := make([]string, 0, len(ids))
	for _, ancestor := range ids {
		if node, ok := t.Unit(ancestor); ok {
			parts = append(parts, node.Slug)
		}
	}
	return strings.Join(parts, "/")
}

func (t Tree) Children(parent *int64) []Unit {
	var children []Unit
	for _, unit := range t.units {
		if parent == nil && unit.Parent == nil || parent != nil && unit.Parent != nil && *unit.Parent == *parent {
			children = append(children, unit)
		}
	}
	return children
}

func Lineage(path string) []int64 {
	if path == "" {
		return nil
	}
	labels := strings.Split(path, ".")
	ids := make([]int64, 0, len(labels))
	for _, label := range labels {
		if id, err := strconv.ParseInt(label, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}
