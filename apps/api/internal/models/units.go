package models

type Unit struct {
	ID       int64          `json:"id" doc:"Unit ID"`
	Path     string         `json:"path" doc:"Slug path such as rd/platform"`
	Parent   *string        `json:"parent" nullable:"true" doc:"Slug path of the parent, null for a top-level unit"`
	Slug     string         `json:"slug" doc:"Slug, unique under the parent"`
	Name     string         `json:"name" doc:"Display name"`
	Kind     string         `json:"kind" doc:"Kind, free text such as department or team; display only"`
	Members  int64          `json:"members" doc:"Active members whose unit is exactly this one"`
	Bindings int64          `json:"bindings" doc:"Bindings on this unit"`
	Settings map[string]any `json:"settings" doc:"Settings set on this unit itself"`
}

type UnitPath struct {
	Unit string `path:"unit" maxLength:"700" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"Slug path of the unit; encode / as %2F"`
}

type UnitInput struct {
	Parent string `json:"parent,omitempty" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"Slug path of the parent; a top-level unit when omitted"`
	Slug   string `json:"slug" pattern:"^[a-z0-9-]{1,64}$" doc:"Lowercase letters, digits and hyphens, 1 to 64 characters"`
	Name   string `json:"name" minLength:"1" maxLength:"200" doc:"Display name"`
	Kind   string `json:"kind,omitempty" maxLength:"100" doc:"Kind, free text"`
}

type UnitPatch struct {
	Parent Nullable[string] `json:"parent,omitempty" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"Move under this parent; null moves the unit to the top level; omitted keeps the parent"`
	Slug   *string          `json:"slug,omitempty" pattern:"^[a-z0-9-]{1,64}$" doc:"New slug; changes the slug path of the unit and all its descendants"`
	Name   *string          `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"New display name"`
	Kind   *string          `json:"kind,omitempty" maxLength:"100" doc:"New kind"`
}

type UnitRequest struct {
	Body UnitInput
}

type UnitUpdate struct {
	UnitPath
	Body UnitPatch
}
