package services

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
)

type pager struct {
	offset int64
	limit  int64
	export bool
	query  string
}

func paging(in any) (pager, error) {
	var w models.Window
	if field := reflect.Indirect(reflect.ValueOf(in)).FieldByName("Window"); field.IsValid() {
		w, _ = field.Interface().(models.Window)
	}
	query := canonical(in)
	if w.Format == "csv" {
		return pager{limit: domain.ExportLimit, export: true, query: query}, nil
	}
	query += fmt.Sprintf("&limit=%d", w.Limit)
	offset, err := domain.DecodeCursor(w.Cursor, query)
	if err != nil {
		return pager{}, err
	}
	return pager{offset: offset, limit: int64(w.Limit), query: query}, nil
}

func paged[T any](w pager, items []T, total int64, facets map[string]map[string]int64) models.Page[T] {
	if items == nil {
		items = []T{}
	}
	if facets == nil {
		facets = map[string]map[string]int64{}
	}
	page := models.Page[T]{Items: items, Total: total, Facets: facets}
	if next := w.offset + int64(len(items)); !w.export && next < total {
		page.Next = new(domain.EncodeCursor(next, w.query))
	}
	return page
}

func (s *Services) exported(ctx context.Context, viewer domain.Viewer, action string, w pager, rows int) error {
	if !w.export {
		return nil
	}
	return record(ctx, s.store, audit{organization: viewer.Organization, actor: viewer, action: action, kind: "export", details: map[string]any{"query": w.query, "rows": rows}})
}

func canonical(in any) string {
	var parts []string
	var walk func(value reflect.Value)
	walk = func(value reflect.Value) {
		kind := value.Type()
		for i := range kind.NumField() {
			field := kind.Field(i)
			if field.Anonymous && field.Type.Kind() == reflect.Struct {
				walk(value.Field(i))
				continue
			}
			name, _, _ := strings.Cut(cmp.Or(field.Tag.Get("query"), field.Tag.Get("path")), ",")
			if name == "" || name == "limit" || name == "cursor" || name == "format" {
				continue
			}
			if text := joined(value.Field(i)); text != "" && text != "false" && text != "0" {
				parts = append(parts, name+"="+text)
			}
		}
	}
	walk(reflect.Indirect(reflect.ValueOf(in)))
	slices.Sort(parts)
	return strings.Join(parts, "&")
}

func joined(value reflect.Value) string {
	if moment, ok := value.Interface().(time.Time); ok {
		if moment.IsZero() {
			return ""
		}
		return moment.UTC().Format(time.RFC3339)
	}
	if value.Kind() != reflect.Slice {
		return fmt.Sprint(value.Interface())
	}
	items := make([]string, value.Len())
	for i := range items {
		items[i] = fmt.Sprint(value.Index(i).Interface())
	}
	return strings.Join(items, ",")
}

func like(q string) *string {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	return new("%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q) + "%")
}

func ordering(sort string) (string, bool) {
	name, descending := strings.CutPrefix(sort, "-")
	return name, descending
}

type catalog[T any] struct {
	key     func(T) string
	sorts   map[string]func(T) any
	filters map[string]func(T) []string
	ranges  map[string]func(T) *time.Time
	search  []func(T) string
}

type criteria struct {
	sort    string
	q       string
	filters map[string][]string
	facets  []string
	from    map[string]time.Time
	to      map[string]time.Time
}

func read(in any) criteria {
	c := criteria{filters: map[string][]string{}, from: map[string]time.Time{}, to: map[string]time.Time{}}
	var walk func(value reflect.Value)
	walk = func(value reflect.Value) {
		kind := value.Type()
		for i := range kind.NumField() {
			field := kind.Field(i)
			if field.Anonymous && field.Type.Kind() == reflect.Struct {
				walk(value.Field(i))
				continue
			}
			name, _, _ := strings.Cut(field.Tag.Get("query"), ",")
			switch {
			case name == "sort":
				c.sort = value.Field(i).String()
			case name == "q":
				c.q = strings.ToLower(strings.TrimSpace(value.Field(i).String()))
			case field.Type == reflect.TypeFor[time.Time]() && !value.Field(i).Interface().(time.Time).IsZero():
				moment := value.Field(i).Interface().(time.Time)
				if base, found := strings.CutSuffix(name, "_from"); found {
					c.from[base] = moment
				} else if base, found := strings.CutSuffix(name, "_to"); found {
					c.to[base] = moment
				}
			case name != "" && field.Type == reflect.TypeFor[[]string]():
				if values := value.Field(i).Interface().([]string); len(values) > 0 {
					c.filters[name] = values
				}
				if field.Tag.Get("facet") == "true" {
					c.facets = append(c.facets, name)
				}
			}
		}
	}
	walk(reflect.Indirect(reflect.ValueOf(in)))
	return c
}

func (c catalog[T]) apply(items []T, in any, w pager) models.Page[T] {
	query := read(in)
	matches := func(item T, skip string) bool {
		if query.q != "" && !slices.ContainsFunc(c.search, func(field func(T) string) bool { return strings.Contains(strings.ToLower(field(item)), query.q) }) {
			return false
		}
		for name, wanted := range query.filters {
			if name == skip {
				continue
			}
			if !slices.ContainsFunc(c.filters[name](item), func(value string) bool { return slices.Contains(wanted, value) }) {
				return false
			}
		}
		for name, from := range query.from {
			if moment := c.ranges[name](item); moment == nil || moment.Before(from) {
				return false
			}
		}
		for name, to := range query.to {
			if moment := c.ranges[name](item); moment == nil || !moment.Before(to) {
				return false
			}
		}
		return true
	}
	facets := map[string]map[string]int64{}
	for _, name := range query.facets {
		counts := map[string]int64{}
		for _, item := range items {
			if matches(item, name) {
				for _, value := range c.filters[name](item) {
					counts[value]++
				}
			}
		}
		facets[name] = counts
	}
	kept := slices.DeleteFunc(slices.Clone(items), func(item T) bool { return !matches(item, "") })
	name, descending := ordering(query.sort)
	if value := c.sorts[name]; value != nil {
		slices.SortStableFunc(kept, func(a, b T) int {
			return cmp.Or(compare(value(a), value(b), descending), strings.Compare(c.key(a), c.key(b)))
		})
	}
	total := int64(len(kept))
	start := min(w.offset, total)
	return paged(w, kept[start:min(start+w.limit, total)], total, facets)
}

func compare(a, b any, descending bool) int {
	direction := 1
	if descending {
		direction = -1
	}
	if a == nil || b == nil || reflect.ValueOf(a).Kind() == reflect.Pointer {
		x, y := reflect.ValueOf(a), reflect.ValueOf(b)
		switch {
		case !x.IsValid() || x.Kind() == reflect.Pointer && x.IsNil():
			if !y.IsValid() || y.Kind() == reflect.Pointer && y.IsNil() {
				return 0
			}
			return 1
		case !y.IsValid() || y.Kind() == reflect.Pointer && y.IsNil():
			return -1
		}
		a, b = x.Elem().Interface(), y.Elem().Interface()
	}
	switch x := a.(type) {
	case string:
		return direction * cmp.Or(strings.Compare(strings.ToLower(x), strings.ToLower(b.(string))), strings.Compare(x, b.(string)))
	case int:
		return direction * cmp.Compare(x, b.(int))
	case int64:
		return direction * cmp.Compare(x, b.(int64))
	case float64:
		return direction * cmp.Compare(x, b.(float64))
	case bool:
		return direction * cmp.Compare(boolean(x), boolean(b.(bool)))
	case time.Time:
		return direction * x.Compare(b.(time.Time))
	}
	return 0
}

func boolean(value bool) int {
	if value {
		return 1
	}
	return 0
}

func some(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	return values
}

func grouped[T any](in any, rows []T, pick func(T) (string, string, int64)) map[string]map[string]int64 {
	facets := map[string]map[string]int64{}
	for _, name := range read(in).facets {
		facets[name] = map[string]int64{}
	}
	for _, row := range rows {
		field, value, count := pick(row)
		if facets[field] == nil {
			facets[field] = map[string]int64{}
		}
		facets[field][value] = count
	}
	return facets
}

type browsing struct {
	viewer domain.Viewer
	input  any
	action string
}

func (c catalog[T]) browse(ctx context.Context, s *Services, b browsing, load func() ([]T, error)) (models.Page[T], error) {
	w, err := paging(b.input)
	if err != nil {
		return models.Page[T]{}, err
	}
	items, err := load()
	if err != nil {
		return models.Page[T]{}, err
	}
	page := c.apply(items, b.input, w)
	return page, s.exported(ctx, b.viewer, b.action, w, len(page.Items))
}

func ancestry(unit *string) []string {
	if unit == nil {
		return nil
	}
	parts := strings.Split(*unit, "/")
	lines := make([]string, len(parts))
	for i := range parts {
		lines[i] = strings.Join(parts[:i+1], "/")
	}
	return lines
}

func one(value string) []string {
	return []string{value}
}

func present(value *string) []string {
	if value == nil {
		return nil
	}
	return []string{*value}
}
