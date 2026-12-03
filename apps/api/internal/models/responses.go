package models

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

type Output[T any] struct {
	Body T
}

type Stored[T any] struct {
	Status int
	Body   T
}

type Secret[T any] struct {
	CacheControl string `header:"Cache-Control" doc:"no-store: the secret in the body is returned only once"`
	Body         T
}

type Nullable[T any] struct {
	Sent  bool
	Null  bool
	Value T
}

func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	n.Sent = true
	if bytes.Equal(data, []byte("null")) {
		n.Null = true
		return nil
	}
	return json.Unmarshal(data, &n.Value)
}

func (n Nullable[T]) Schema(r huma.Registry) *huma.Schema {
	schema := r.Schema(reflect.TypeOf(n.Value), true, "")
	schema.Nullable = true
	return schema
}

func (n Nullable[T]) Pointer() *T {
	if !n.Sent || n.Null {
		return nil
	}
	return &n.Value
}
