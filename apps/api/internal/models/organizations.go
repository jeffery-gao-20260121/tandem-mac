package models

import "time"

type Organization struct {
	ID         string  `json:"id" format:"uuid" doc:"Organization ID"`
	Name       string  `json:"name" doc:"Name"`
	ExternalID *string `json:"external_id" nullable:"true" doc:"ID of the organization in the external application, null when not set"`
	Active     bool    `json:"active" doc:"Whether the organization is enabled"`
}

type OrganizationSummary struct {
	Organization
	Members  int64       `json:"members" doc:"Active members now"`
	Usage    Consumption `json:"usage" doc:"Consumption in the range"`
	Previous Consumption `json:"previous" doc:"Consumption in the period of the same length right before the range, up to the same moment"`
	Seen     *time.Time  `json:"seen_at" nullable:"true" doc:"Start of the latest turn of the organization, null when it has none"`
}

type Candidate struct {
	ID    string  `json:"id" format:"uuid" doc:"Member ID of the active member"`
	Email string  `json:"email" doc:"Email"`
	Name  string  `json:"name" doc:"Name"`
	Unit  *string `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
	Admin bool    `json:"admin" doc:"Whether the member holds the admin role on the organization, directly or through a group"`
}

type OrganizationInput struct {
	Name       string `json:"name" minLength:"1" maxLength:"200" doc:"Name"`
	ExternalID string `json:"external_id,omitempty" minLength:"1" maxLength:"200" doc:"ID of the organization in the external application, unique when given"`
	Admin      string `json:"admin,omitempty" maxLength:"320" doc:"Email of the first organization admin: an active member with the admin role on the organization, created with the organization"`
}

type OrganizationRegistration struct {
	ExternalID string `json:"external_id" minLength:"1" maxLength:"200" doc:"ID of the organization in the external application; registering the same ID again renames the organization and leaves it enabled or disabled"`
	Name       string `json:"name" minLength:"1" maxLength:"200" doc:"Name"`
}

type OrganizationRegistrationRequest struct {
	Body OrganizationRegistration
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

type OrganizationsInput struct {
	DaysInput
	Window
	Sort   string   `query:"sort" enum:"name,-name,members,-members,users,-users,turns,-turns,tokens,-tokens,cost,-cost,seen_at,-seen_at" default:"name" doc:"Field to sort by, - in front for descending; the ID breaks ties"`
	Q      string   `query:"q" maxLength:"200" search:"name,external_id" doc:"Case-insensitive search in name, external_id"`
	Active []string `query:"active" enum:"true,false" facet:"true" doc:"true for enabled organizations, false for disabled ones"`
}

type CandidatesInput struct {
	OrganizationPath
	Window
	Sort  string   `query:"sort" enum:"name,-name,email,-email" doc:"Field to sort by, - in front for descending; organization admins first and then by name when omitted"`
	Q     string   `query:"q" maxLength:"200" search:"name,email" doc:"Case-insensitive search in name, email"`
	Admin []string `query:"admin" enum:"true,false" facet:"true" doc:"true for organization admins"`
}
