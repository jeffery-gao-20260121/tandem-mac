package api

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"reflect"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

var spreadsheet = huma.Format{
	Marshal: func(w io.Writer, body any) error {
		value := reflect.Indirect(reflect.ValueOf(body))
		if value.Kind() != reflect.Struct {
			return errors.New("only lists can be written as CSV")
		}
		items := value.FieldByName("Items")
		if !items.IsValid() || items.Kind() != reflect.Slice {
			return errors.New("only lists can be written as CSV")
		}
		columns := names(items.Type().Elem())
		writer := csv.NewWriter(w)
		if _, err := w.Write(bom); err != nil {
			return err
		}
		if err := writer.Write(columns); err != nil {
			return err
		}
		for i := range items.Len() {
			raw, err := json.Marshal(items.Index(i).Interface())
			if err != nil {
				return err
			}
			var object map[string]json.RawMessage
			if err := json.Unmarshal(raw, &object); err != nil {
				return err
			}
			row := make([]string, len(columns))
			for j, column := range columns {
				row[j] = cell(object[column])
			}
			if err := writer.Write(row); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	},
	Unmarshal: func([]byte, any) error { return errors.New("CSV request bodies are not supported") },
}

func names(kind reflect.Type) []string {
	for kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	if kind.Kind() != reflect.Struct {
		return []string{"value"}
	}
	var columns []string
	for i := range kind.NumField() {
		field := kind.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		switch {
		case name == "-" || !field.IsExported():
		case field.Anonymous && name == "":
			columns = append(columns, names(field.Type)...)
		default:
			columns = append(columns, cmp.Or(name, field.Name))
		}
	}
	return columns
}

func cell(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	switch {
	case len(trimmed) == 0 || string(trimmed) == "null":
		return ""
	case trimmed[0] == '"':
		var text string
		_ = json.Unmarshal(trimmed, &text)
		if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
			return "'" + text
		}
		return text
	case trimmed[0] == '[':
		var texts []string
		if json.Unmarshal(trimmed, &texts) == nil {
			return strings.Join(texts, "; ")
		}
	}
	return string(trimmed)
}

func listed[T any](body T, format, name string, err error) (*models.Listing[T], error) {
	if err != nil {
		return nil, err
	}
	out := &models.Listing[T]{Body: body}
	if format == "csv" {
		out.ContentType = "text/csv; charset=utf-8"
		out.Disposition = mime.FormatMediaType("attachment", map[string]string{"filename": fmt.Sprintf("tandem-%s-%s.csv", name, time.Now().UTC().Format(time.DateOnly))})
	}
	return out, nil
}

func annotate[I any](op huma.Operation) huma.Operation {
	var sorts, filters, facets, search []string
	var walk func(kind reflect.Type)
	walk = func(kind reflect.Type) {
		for i := range kind.NumField() {
			field := kind.Field(i)
			if field.Anonymous && field.Type.Kind() == reflect.Struct {
				walk(field.Type)
				continue
			}
			name, _, _ := strings.Cut(field.Tag.Get("query"), ",")
			switch name {
			case "sort":
				sorts = strings.Split(field.Tag.Get("enum"), ",")
			case "q":
				search = strings.Split(field.Tag.Get("search"), ",")
			case "", "limit", "cursor", "format":
			default:
				filters = append(filters, name)
				if field.Tag.Get("facet") == "true" {
					facets = append(facets, name)
				}
			}
		}
	}
	walk(reflect.TypeFor[I]())
	var lines []string
	if len(sorts) > 0 {
		var fields []string
		for _, value := range sorts {
			if !strings.HasPrefix(value, "-") {
				fields = append(fields, value)
			}
		}
		lines = append(lines, "Sortable: "+strings.Join(fields, ", ")+"; prefix - for descending.")
	}
	if len(filters) > 0 {
		lines = append(lines, "Filters: "+strings.Join(filters, ", ")+"; comma-separated values match any of them.")
	}
	if len(facets) > 0 {
		lines = append(lines, "Facets: "+strings.Join(facets, ", ")+".")
	}
	if len(search) > 0 && search[0] != "" {
		lines = append(lines, "q searches: "+strings.Join(search, ", ")+".")
	}
	op.Description = strings.TrimSpace(op.Description + "\n\n" + strings.Join(lines, "\n"))
	return op
}

var bom = []byte{0xef, 0xbb, 0xbf}
