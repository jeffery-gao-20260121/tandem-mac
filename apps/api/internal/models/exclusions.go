package models

import "time"

type Exclusion struct {
	ID               int64             `json:"id" doc:"Exclusion ID"`
	Organization     *string           `json:"organization" nullable:"true" format:"uuid" doc:"Organization the exclusion applies to, null for every organization"`
	OrganizationName *string           `json:"organization_name" nullable:"true" doc:"Name of that organization, null for every organization"`
	Selector         map[string]string `json:"selector" doc:"Label key or email to pattern; data matching every key is not uploaded or stored; * matches any characters, case is ignored"`
	Created          time.Time         `json:"created_at" doc:"Creation time"`
}

type ExclusionInput struct {
	Organization *string           `json:"organization,omitempty" format:"uuid" doc:"Organization the exclusion applies to; every organization when omitted"`
	Selector     map[string]string `json:"selector" doc:"Label key (repository, folder, project) or email to pattern, at least one; data matching every key is not uploaded or stored; * matches any characters, case is ignored"`
}

type ExclusionsInput struct {
	Window
	Sort string `query:"sort" enum:"created_at,-created_at" default:"-created_at" doc:"Field to sort by, - in front for descending"`
	Q    string `query:"q" maxLength:"200" search:"organization_name,selector" doc:"Case-insensitive search in organization_name and the patterns"`
}

type ExclusionPath struct {
	ID int64 `path:"id" minimum:"1" doc:"Exclusion ID"`
}
