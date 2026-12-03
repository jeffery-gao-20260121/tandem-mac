package models

import "time"

type AuditInput struct {
	Actor  string `query:"actor" maxLength:"300" doc:"Email of a user, key:<id> for an API key, admin for the administrator, or system"`
	Action string `query:"action" pattern:"^[a-z]+(\\.[a-z]+){0,2}$" doc:"Action such as iam.bindings.create, or a prefix such as iam.bindings"`
	Target string `query:"target" maxLength:"300" doc:"ID of the object, such as an email"`
	Days   int    `query:"days" enum:"1,7,30,90" default:"7" doc:"The last 1, 7, 30 or 90 days"`
	Page   int    `query:"page" minimum:"1" default:"1" doc:"Page of 50 entries, latest first, starting at 1"`
}

type SystemAuditInput struct {
	AuditInput
	Organization string `query:"organization" format:"uuid" doc:"Only the entries about this organization"`
}

type Audit struct {
	ID           int64     `json:"id" doc:"Entry ID"`
	At           time.Time `json:"at" doc:"Time of the action"`
	Organization *string   `json:"organization" nullable:"true" format:"uuid" doc:"Organization the action concerns, null for actions on the system"`
	Actor        string    `json:"actor" doc:"Email of a user, key:<id> for an API key, admin for the administrator, or system"`
	Action       string    `json:"action" doc:"<domain>.<resource>.<operation>, such as iam.units.move"`
	TargetType   *string   `json:"target_type" nullable:"true" doc:"Type of the object, such as member or unit"`
	TargetID     *string   `json:"target_id" nullable:"true" doc:"ID of the object, such as an email or a unit ID"`
	Details      any       `json:"details" doc:"What changed and how many, null when nothing"`
}

type AuditPage struct {
	Audits []Audit `json:"audits" doc:"Entries of the page, latest first"`
	Total  int64   `json:"total" doc:"Entries that match the filters, on every page"`
}
