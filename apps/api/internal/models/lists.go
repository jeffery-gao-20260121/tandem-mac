package models

const Ceiling = 100_000

type Window struct {
	Limit  int    `query:"limit" default:"50" minimum:"1" maximum:"200" doc:"Items per page, at most 200"`
	Cursor string `query:"cursor" maxLength:"512" doc:"next_cursor of the previous page; it only works with the same filters, sort and search"`
	Format string `query:"format" enum:"json,csv" default:"json" doc:"csv returns every matching item, at most 100,000, with the same filters, sort and search and without pages; every export is audited"`
}

type Page[T any] struct {
	Items  []T                         `json:"items" doc:"Items of this page"`
	Next   *string                     `json:"next_cursor" doc:"Cursor of the next page, null on the last page"`
	Total  int64                       `json:"total" doc:"Items that match the filters and the search"`
	Facets map[string]map[string]int64 `json:"facets" doc:"For each faceted field, how many items have each value under the search and the other filters"`
}

type Listing[T any] struct {
	ContentType string `header:"Content-Type"`
	Disposition string `header:"Content-Disposition"`
	Body        T
}
