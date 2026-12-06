package models

import "time"

type Project struct {
	ID       int64      `json:"id" doc:"Project ID"`
	Slug     string     `json:"slug" doc:"Slug, unique in the organization; what .tandem.json names"`
	Name     string     `json:"name" doc:"Display name"`
	Kind     string     `json:"kind" doc:"Kind, free text such as customer or product; display only"`
	Unit     *string    `json:"unit" nullable:"true" doc:"Slug path of the owning unit, null when the organization owns it"`
	Status   string     `json:"status" enum:"active,archived" doc:"Active or archived"`
	Archived *time.Time `json:"archived_at" nullable:"true" doc:"Archive time; turns started after it are not attributed to the project"`
	Budget   *float64   `json:"budget" nullable:"true" doc:"Monthly budget in USD, a soft limit"`
	Spent    *float64   `json:"spent" nullable:"true" doc:"Estimated cost of this month's turns attributed to the project, in its report_timezone; null unless your tandem.reports.read covers the project"`
	Rules    []Rule     `json:"rules" doc:"Attribution rules by priority"`
}

type Rule struct {
	Priority int32             `json:"priority" minimum:"0" maximum:"10000" doc:"Lower numbers are tried first, 100 by default"`
	Selector map[string]string `json:"selector" doc:"Label key to pattern; every key must match; * matches any characters, case is ignored"`
}

type ProjectPath struct {
	Project string `path:"project" pattern:"^[a-z0-9-]{1,64}$" doc:"Slug of the project"`
}

type ProjectsInput struct {
	Window
	Sort   string   `query:"sort" enum:"name,-name,slug,-slug,kind,-kind,unit,-unit,budget,-budget,spent,-spent" default:"name" doc:"Field to sort by, - in front for descending; the slug breaks ties"`
	Q      string   `query:"q" maxLength:"200" search:"name,slug,kind" doc:"Case-insensitive search in name, slug, kind"`
	Unit   []string `query:"unit" doc:"Slug paths: only projects owned by these units"`
	Status []string `query:"status" enum:"active,archived" facet:"true" doc:"active, archived"`
	Kind   []string `query:"kind" facet:"true" doc:"Kinds such as 客户"`
}

type ProjectInput struct {
	Slug   string   `json:"slug" pattern:"^[a-z0-9-]{1,64}$" doc:"Lowercase letters, digits and hyphens, 1 to 64 characters; cannot change later"`
	Name   string   `json:"name" minLength:"1" maxLength:"200" doc:"Display name"`
	Kind   string   `json:"kind,omitempty" maxLength:"100" doc:"Kind, free text"`
	Unit   *string  `json:"unit,omitempty" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"Slug path of the owning unit; the organization when omitted"`
	Budget *float64 `json:"budget,omitempty" minimum:"0" maximum:"9999999999" doc:"Monthly budget in USD"`
	Rules  []Rule   `json:"rules,omitempty" maxItems:"50" doc:"Attribution rules"`
}

type ProjectPatch struct {
	Name   *string           `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"New display name"`
	Kind   *string           `json:"kind,omitempty" maxLength:"100" doc:"New kind"`
	Unit   Nullable[string]  `json:"unit,omitempty" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"New owning unit, null for the organization"`
	Budget Nullable[float64] `json:"budget,omitempty" minimum:"0" maximum:"9999999999" doc:"New monthly budget, null for none"`
	Status *string           `json:"status,omitempty" enum:"active,archived" doc:"archived stops attributing turns started from now on; active restores it"`
}

type Rules struct {
	Rules []Rule `json:"rules" maxItems:"50" doc:"Every rule of the project, replacing the current ones"`
}

type ProjectRequest struct {
	Body ProjectInput
}

type ProjectUpdate struct {
	ProjectPath
	Body ProjectPatch
}

type RulesRequest struct {
	ProjectPath
	Body Rules
}
