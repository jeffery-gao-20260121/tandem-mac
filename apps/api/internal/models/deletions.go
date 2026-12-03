package models

import "time"

type Deletion struct {
	ID        string     `json:"id" format:"uuid" doc:"Request ID"`
	Email     string     `json:"email" doc:"Email of the member who asked to delete their data"`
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
