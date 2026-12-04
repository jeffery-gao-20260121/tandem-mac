package models

import "time"

type Key struct {
	ID           string     `json:"id" format:"uuid" doc:"Key ID"`
	Level        string     `json:"level" enum:"system,organization,user" doc:"Level"`
	Organization *string    `json:"organization" nullable:"true" doc:"Organization the key belongs to, null for system keys"`
	Email        *string    `json:"email" nullable:"true" doc:"Member the key belongs to, only for user keys"`
	Name         string     `json:"name" doc:"Name"`
	Hint         string     `json:"hint" doc:"Last 4 characters of the key"`
	Permissions  []string   `json:"permissions" doc:"Permissions carried by the key"`
	Creator      *string    `json:"creator" nullable:"true" doc:"Email of the user who created the key, system for the command line, null when an API key created it"`
	Parent       *string    `json:"parent" nullable:"true" doc:"ID of the API key that created this key"`
	Created      time.Time  `json:"created_at" doc:"Creation time"`
	Expires      *time.Time `json:"expires_at" nullable:"true" doc:"Expiry time, null when the key does not expire"`
	Used         *time.Time `json:"used_at" nullable:"true" doc:"Last use, null when never used"`
}

type KeyInput struct {
	Name        string   `json:"name" minLength:"1" maxLength:"100" doc:"Name"`
	Permissions []string `json:"permissions" minItems:"1" uniqueItems:"true" doc:"Permissions of the registry the key carries; they can only narrow what its creator has"`
	Days        *int     `json:"expires_in_days,omitempty" minimum:"1" maximum:"365" doc:"Days until the key expires; required for organization and user keys"`
}

type IssuedKey struct {
	ID          string     `json:"id" format:"uuid" doc:"Key ID"`
	Key         string     `json:"key" doc:"The full key, returned only this once"`
	Permissions []string   `json:"permissions" doc:"Permissions"`
	Expires     *time.Time `json:"expires_at" nullable:"true" doc:"Expiry time, null when the key does not expire"`
}

type Caller struct {
	Level        string     `json:"level" enum:"system,organization,user" doc:"Level of the calling key"`
	Organization *string    `json:"organization" nullable:"true" doc:"Organization of the key, null for system keys"`
	Email        *string    `json:"email" nullable:"true" doc:"Member of the key, only for user keys"`
	Permissions  []string   `json:"permissions" doc:"Permissions carried by the key"`
	Expires      *time.Time `json:"expires_at" nullable:"true" doc:"Expiry time, null when the key does not expire"`
}

type KeyPath struct {
	ID string `path:"id" format:"uuid" doc:"Key ID"`
}

type KeyRequest struct {
	Body KeyInput
}

type OrganizationKeyRequest struct {
	OrganizationPath
	Body KeyInput
}

type MemberKeyRequest struct {
	OrganizationPath
	MemberPath
	Body KeyInput
}

type Sync struct {
	URL     string `json:"url" format:"uri" doc:"SCIM base URL to enter at the identity provider"`
	Keys    []Key  `json:"keys" doc:"Keys of the organization that carry iam.scim"`
	Members int64  `json:"members" doc:"Members maintained by SCIM"`
	Groups  int64  `json:"groups" doc:"Groups maintained by SCIM"`
}

type KeysInput struct {
	Window
	Sort       string   `query:"sort" enum:"name,-name,created_at,-created_at,expires_at,-expires_at,used_at,-used_at" default:"-created_at" doc:"Field to sort by, - in front for descending; the ID breaks ties"`
	Q          string   `query:"q" maxLength:"200" search:"name,hint,email,creator" doc:"Case-insensitive search in name, hint, email, creator"`
	Level      []string `query:"level" enum:"system,organization,user" facet:"true" doc:"system, organization, user"`
	Permission []string `query:"permission" doc:"Only keys that carry any of these permissions"`
}
