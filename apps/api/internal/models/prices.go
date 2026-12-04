package models

import "time"

type Rates struct {
	Input        float64 `json:"input" minimum:"0" maximum:"999999" doc:"USD per million input tokens"`
	Output       float64 `json:"output" minimum:"0" maximum:"999999" doc:"USD per million output tokens"`
	CacheRead    float64 `json:"cache_read" minimum:"0" maximum:"999999" doc:"USD per million tokens read from the cache"`
	CacheWrite5m float64 `json:"cache_write_5m" minimum:"0" maximum:"999999" doc:"USD per million tokens written to the 5-minute cache"`
	CacheWrite1h float64 `json:"cache_write_1h" minimum:"0" maximum:"999999" doc:"USD per million tokens written to the 1-hour cache"`
}

type Price struct {
	Model     string `json:"model" doc:"Model ID"`
	Effective string `json:"effective" format:"date" doc:"First day the price applies, in UTC"`
	Rates
}

type PricePath struct {
	Model     string `path:"model" minLength:"1" maxLength:"64" doc:"Model ID as reported by Claude Code"`
	Effective string `path:"effective" format:"date" doc:"First day the price applies, in UTC"`
}

type PriceRequest struct {
	PricePath
	Body Rates
}

type Unpriced struct {
	Model string    `json:"model" doc:"Model ID"`
	Turns int64     `json:"turns" doc:"Turns that used the model and have no estimated cost"`
	Seen  time.Time `json:"seen_at" doc:"Start of the latest such turn"`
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
	Sort  string   `query:"sort" enum:"model,-model,effective,-effective" default:"model" doc:"Field to sort by, - in front for descending; the effective date breaks ties"`
	Q     string   `query:"q" maxLength:"200" search:"model" doc:"Case-insensitive search in model"`
	Model []string `query:"model" facet:"true" doc:"Model IDs"`
}

type UnpricedInput struct {
	Window
	Sort string `query:"sort" enum:"model,-model,turns,-turns,seen_at,-seen_at" default:"-turns" doc:"Field to sort by, - in front for descending; the model breaks ties"`
	Q    string `query:"q" maxLength:"200" search:"model" doc:"Case-insensitive search in model"`
}
