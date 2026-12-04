package models

import "time"

type Deletion struct {
	ID        string     `json:"id" format:"uuid" doc:"Request ID"`
	Member    string     `json:"member" format:"uuid" doc:"Member ID of who asked to delete their data"`
	Email     string     `json:"email" doc:"Email of the member"`
	Name      string     `json:"name" doc:"Name of the member"`
	Unit      *string    `json:"unit" nullable:"true" doc:"Slug path of the member's unit, null when unassigned"`
	Status    string     `json:"status" enum:"pending,done,rejected" doc:"Pending, done or rejected"`
	Requested time.Time  `json:"requested_at" doc:"Time of the request"`
	Handled   *time.Time `json:"handled_at" nullable:"true" doc:"Time it was handled, null while pending"`
	Handler   *string    `json:"handler" nullable:"true" doc:"Email of who handled it, null while pending"`
	Note      *string    `json:"note" nullable:"true" doc:"Note of the handler"`
}

type DeletionPatch struct {
	Status string `json:"status" enum:"done,rejected" doc:"done deletes the member's statistics and weekly reports in this organization and their Langfuse traces, revokes their tokens and deactivates them; rejected only closes the request"`
	Note   string `json:"note,omitempty" maxLength:"500" doc:"Note of the handler"`
}

type DeletionUpdate struct {
	ID   string `path:"id" format:"uuid" doc:"Request ID"`
	Body DeletionPatch
}

type DeletionsInput struct {
	Window
	Sort        string    `query:"sort" enum:"requested_at,-requested_at,handled_at,-handled_at,name,-name" default:"-requested_at" doc:"Field to sort by, - in front for descending; the ID breaks ties"`
	Q           string    `query:"q" maxLength:"200" search:"name,email,note" doc:"Case-insensitive search in name, email, note"`
	Unit        []string  `query:"unit" doc:"Slug paths: only requests of members of these units and the units below them"`
	Status      []string  `query:"status" enum:"pending,done,rejected" facet:"true" doc:"pending, done, rejected"`
	HandledFrom time.Time `query:"handled_at_from" doc:"Only requests handled at or after this time (ISO 8601)"`
	HandledTo   time.Time `query:"handled_at_to" doc:"Only requests handled before this time (ISO 8601)"`
}
