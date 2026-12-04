package domain

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

type Observation struct {
	ID       string           `json:"id"`
	Trace    string           `json:"traceId"`
	Parent   string           `json:"parentObservationId"`
	Type     string           `json:"type"`
	Name     string           `json:"name"`
	Start    time.Time        `json:"startTime"`
	End      *time.Time       `json:"endTime"`
	Level    string           `json:"level"`
	User     string           `json:"userId"`
	Session  string           `json:"sessionId"`
	Input    json.RawMessage  `json:"input"`
	Output   json.RawMessage  `json:"output"`
	Metadata map[string]any   `json:"metadata"`
	Usage    map[string]int64 `json:"usageDetails"`
}

type Query struct {
	From    time.Time
	To      time.Time
	User    string
	Session string
	Trace   string
	Type    string
	Root    bool
	Fields  []string
	Expand  []string
}

type Archive interface {
	Observations(ctx context.Context, q Query) ([]Observation, error)
	Health(ctx context.Context) error
	Delete(ctx context.Context, traces []string) error
	Models(ctx context.Context) ([]Model, error)
}

func Trace(session string, turn int) string {
	sum := sha256.Sum256([]byte(TurnID(session, turn)))
	return hex.EncodeToString(sum[:16])
}
