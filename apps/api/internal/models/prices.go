package models

import "time"

type Rates struct {
	Input        *float64 `json:"input" nullable:"true" doc:"USD per million input tokens; null when Langfuse has no price for them"`
	Output       *float64 `json:"output" nullable:"true" doc:"USD per million output tokens; null when Langfuse has no price for them"`
	CacheRead    *float64 `json:"cache_read" nullable:"true" doc:"USD per million tokens read from the cache; null when Langfuse has no price for them"`
	CacheWrite5m *float64 `json:"cache_write_5m" nullable:"true" doc:"USD per million tokens written to the 5-minute cache, the general cache write price when Langfuse has no 5-minute price; null when it has neither"`
	CacheWrite1h *float64 `json:"cache_write_1h" nullable:"true" doc:"USD per million tokens written to the 1-hour cache, the general cache write price when Langfuse has no 1-hour price; null when it has neither"`
}

type Price struct {
	Model    string     `json:"model" doc:"Model ID as reported by Claude Code"`
	Turns    int64      `json:"turns" doc:"Turns that used the model"`
	Unpriced int64      `json:"unpriced" doc:"Turns that used the model and have no estimated cost; they get one at the next price refresh once Langfuse has a price"`
	Seen     time.Time  `json:"seen_at" doc:"Start of the latest turn that used the model"`
	Priced   bool       `json:"priced" doc:"Whether new turns of the model get an estimated cost: a Langfuse model matches it and has a default price tier"`
	Langfuse string     `json:"langfuse_model,omitempty" doc:"Name of the Langfuse model that matches; absent when none does"`
	Pattern  string     `json:"match_pattern,omitempty" doc:"Match pattern of that Langfuse model"`
	Scope    string     `json:"scope,omitempty" enum:"project,organization,langfuse" doc:"Who defined that Langfuse model: the Langfuse project, its organization, or Langfuse"`
	Start    *time.Time `json:"start_date" nullable:"true" doc:"Start date of that Langfuse model; among models of the same scope the latest one wins"`
	Rates
}

type Period struct {
	From string `json:"from" format:"date" doc:"First day, in UTC"`
	To   string `json:"to" format:"date" doc:"Last day, in UTC, included"`
}

type PeriodRequest struct {
	Body Period
}

type Recomputation struct {
	Updated int64 `json:"updated" doc:"Usage rows whose estimated cost was recomputed"`
}

type PricesInput struct {
	Window
	Sort   string   `query:"sort" enum:"model,-model,turns,-turns,seen_at,-seen_at" default:"-turns" doc:"Field to sort by, - in front for descending; the model breaks ties"`
	Q      string   `query:"q" maxLength:"200" search:"model,langfuse_model" doc:"Case-insensitive search in model and langfuse_model"`
	Priced []string `query:"priced" enum:"true,false" facet:"true" doc:"true for models whose new turns get an estimated cost, false for the others"`
}
