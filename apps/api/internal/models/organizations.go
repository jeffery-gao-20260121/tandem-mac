package models

type Organization struct {
	ID         string  `json:"id" format:"uuid" doc:"Organization ID"`
	Name       string  `json:"name" doc:"Name"`
	ExternalID *string `json:"external_id" nullable:"true" doc:"ID of the organization in the external application, null when not set"`
	Active     bool    `json:"active" doc:"Whether the organization is enabled"`
}

type OrganizationSummary struct {
	Organization
	Members int64 `json:"members" doc:"Active members"`
}

type Candidate struct {
	Email string  `json:"email" doc:"Email of the active member"`
	Name  string  `json:"name" doc:"Name"`
	Unit  *string `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
	Admin bool    `json:"admin" doc:"Whether the member holds the admin role on the organization, directly or through a group"`
}

type OrganizationInput struct {
	Name       string `json:"name" minLength:"1" maxLength:"200" doc:"Name"`
	ExternalID string `json:"external_id,omitempty" minLength:"1" maxLength:"200" doc:"ID of the organization in the external application, unique when given"`
	Admin      string `json:"admin,omitempty" maxLength:"320" doc:"Email of the first organization admin: an active member with the admin role on the organization, created with the organization"`
}

type OrganizationPatch struct {
	Name   *string `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"New name"`
	Active *bool   `json:"active,omitempty" doc:"Enable or disable the organization"`
}

type OrganizationPath struct {
	Organization string `path:"organization" format:"uuid" doc:"Organization ID"`
}

type OrganizationRequest struct {
	Body OrganizationInput
}

type OrganizationUpdate struct {
	OrganizationPath
	Body OrganizationPatch
}
