package models

import "net/http"

type Me struct {
	Email         *string        `json:"email" nullable:"true" doc:"Email of the signed-in person, null for the administrator"`
	Admin         bool           `json:"admin" doc:"Whether the signed-in person is the administrator: it alone uses the system area, and inside an organization it impersonates the member in member"`
	Confined      bool           `json:"confined" doc:"Whether the session is confined to its organization: it started through a one-time login link and cannot switch organization"`
	Organization  *Organization  `json:"organization,omitempty" doc:"Current organization, absent when none is selected"`
	Organizations []Organization `json:"organizations" doc:"Organizations the session can enter: every organization for the administrator"`
	Member        *Member        `json:"member,omitempty" doc:"The member the session acts as in the current organization: the signed-in member, the member the administrator impersonates, or the member of a user key; absent when no organization is selected and for organization keys"`
	Key           *Caller        `json:"key,omitempty" doc:"The API key of the request, absent for sessions"`
	Permissions   []Access       `json:"permissions" doc:"Permissions in effect in the current organization with at least one scope, in registry order: those of the member in member, narrowed to the permissions of a user key; those of an organization key on the organization; empty when no organization is selected. The website shows menus and buttons by them, the api decides"`
}

type Switch struct {
	Organization string `json:"organization" format:"uuid" doc:"ID of the organization to enter"`
	Member       string `json:"member,omitempty" format:"uuid" doc:"Member ID of the active member to impersonate: required for the administrator, refused for everyone else"`
}

type SwitchRequest struct {
	Body Switch
}

type MeOutput struct {
	Cookie http.Cookie `header:"Set-Cookie" doc:"Session cookie"`
	Body   Me
}

type Access struct {
	Permission string   `json:"permission" doc:"Permission"`
	Scopes     []string `json:"scopes" doc:"organization when it covers the whole organization; otherwise unit:<slug path>, project:<slug>, self and reports, the caller's own unit written as unit:<slug path>"`
}
