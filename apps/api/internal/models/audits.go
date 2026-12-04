package models

import "time"

type AuditInput struct {
	Window
	Sort       string   `query:"sort" enum:"at,-at,actor,-actor,action,-action" default:"-at" doc:"Field to sort by, - in front for descending; the ID breaks ties"`
	Q          string   `query:"q" maxLength:"200" search:"actor,action,target_id,actor_name,actor_email" doc:"Case-insensitive search in actor, action, target_id, actor_name, actor_email"`
	Actor      []string `query:"actor" doc:"user:<member ID> for members, key:<id> for API keys, admin for the administrator, or system"`
	Action     []string `query:"action" doc:"Actions such as iam.bindings.create, or prefixes such as iam.bindings"`
	TargetType []string `query:"target_type" facet:"true" doc:"Types of the object, such as member or unit"`
	TargetID   []string `query:"target_id" doc:"IDs of the object, such as a member ID"`
	Days       int      `query:"days" enum:"1,7,30,90" default:"7" doc:"The last 1, 7, 30 or 90 days"`
}

type SystemAuditInput struct {
	AuditInput
	Organization []string `query:"organization" doc:"Only the entries about these organization IDs"`
}

type Audit struct {
	ID           int64     `json:"id" doc:"Entry ID"`
	At           time.Time `json:"at" doc:"Time of the action"`
	Organization *string   `json:"organization" nullable:"true" format:"uuid" doc:"Organization the action concerns, null for actions on the system"`
	Actor        string    `json:"actor" doc:"user:<member ID> for a member, key:<id> for an API key, admin for the administrator, or system"`
	ActorName    *string   `json:"actor_name" nullable:"true" doc:"Name of the member of a user:<member ID> actor"`
	ActorEmail   *string   `json:"actor_email" nullable:"true" doc:"Email of the member of a user:<member ID> actor"`
	Action       string    `json:"action" doc:"<domain>.<resource>.<operation>, such as iam.units.move"`
	TargetType   *string   `json:"target_type" nullable:"true" doc:"Type of the object, such as member or unit"`
	TargetID     *string   `json:"target_id" nullable:"true" doc:"ID of the object, such as a member ID or a unit ID"`
	Details      any       `json:"details" doc:"What changed and how many, null when nothing; member holds the member ID the administrator impersonated"`
	MemberName   *string   `json:"member_name" nullable:"true" doc:"Name of the member in details.member"`
	MemberEmail  *string   `json:"member_email" nullable:"true" doc:"Email of the member in details.member"`
}

type AuditSummary struct {
	Timezone       string        `json:"timezone" doc:"Time zone of the days"`
	Range          Span          `json:"range" doc:"Days of the range"`
	Total          int64         `json:"total" doc:"Entries in the range"`
	Today          int64         `json:"today" doc:"Entries today"`
	Impersonations int64         `json:"impersonations" doc:"Impersonations started or switched in the range: system.impersonations.start and system.impersonations.switch"`
	Actions        []ActionCount `json:"actions" doc:"Entries by action in the range, most first"`
	Days           []DateCount   `json:"days" doc:"Entries of each day of the range, oldest first"`
}

type ActionCount struct {
	Action string `json:"action" doc:"Action, such as iam.members.update"`
	Count  int64  `json:"count" doc:"Entries"`
}

type DateCount struct {
	Date  string `json:"date" format:"date" doc:"Day in the time zone of the summary"`
	Count int64  `json:"count" doc:"Entries"`
}
