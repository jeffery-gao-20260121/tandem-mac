package models

type Group struct {
	ID         int64        `json:"id" doc:"Group ID"`
	Slug       string       `json:"slug" doc:"Slug, unique in the organization"`
	Name       string       `json:"name" doc:"Display name"`
	Source     string       `json:"source" enum:"manual,synced" doc:"manual groups are edited on the website, synced ones come from SCIM"`
	ExternalID *string      `json:"external_id" nullable:"true" doc:"ID of the group at the identity provider"`
	Bindings   int64        `json:"bindings" doc:"Bindings of the group"`
	Members    []Membership `json:"members" doc:"Members of the group; GET /api/iam/groups/{group}/members pages, sorts and searches them"`
}

type Membership struct {
	Member string `json:"member" format:"uuid" doc:"Member ID"`
	Email  string `json:"email" doc:"Email of the member"`
	Name   string `json:"name" doc:"Name of the member"`
	Source string `json:"source" enum:"manual,synced" doc:"Who added the member: the website or SCIM"`
}

type GroupPath struct {
	Group string `path:"group" pattern:"^[a-z0-9-]{1,64}$" doc:"Slug of the group"`
}

type GroupInput struct {
	Slug string `json:"slug" pattern:"^[a-z0-9-]{1,64}$" doc:"Lowercase letters, digits and hyphens, 1 to 64 characters; cannot change later"`
	Name string `json:"name" minLength:"1" maxLength:"200" doc:"Display name"`
}

type GroupPatch struct {
	Name string `json:"name" minLength:"1" maxLength:"200" doc:"New display name"`
}

type GroupRequest struct {
	Body GroupInput
}

type GroupUpdate struct {
	GroupPath
	Body GroupPatch
}

type GroupMemberPath struct {
	GroupPath
	MemberPath
}

type GroupsInput struct {
	Window
	Sort   string   `query:"sort" enum:"name,-name,slug,-slug,members,-members,bindings,-bindings" default:"name" doc:"Field to sort by, - in front for descending; the slug breaks ties"`
	Q      string   `query:"q" maxLength:"200" search:"name,slug" doc:"Case-insensitive search in name, slug"`
	Source []string `query:"source" enum:"manual,synced" facet:"true" doc:"manual, synced"`
}

type GroupMembersInput struct {
	GroupPath
	Window
	Sort   string   `query:"sort" enum:"name,-name,email,-email" default:"name" doc:"Field to sort by, - in front for descending; the email breaks ties"`
	Q      string   `query:"q" maxLength:"200" search:"name,email" doc:"Case-insensitive search in name, email"`
	Source []string `query:"source" enum:"manual,synced" facet:"true" doc:"manual, synced"`
}
