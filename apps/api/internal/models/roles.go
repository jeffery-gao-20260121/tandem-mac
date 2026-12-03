package models

type Role struct {
	Slug        string   `json:"slug" doc:"Role slug"`
	Name        string   `json:"name" doc:"Name of a custom role; empty for predefined roles, whose names are role.<slug> in the language packs"`
	Description string   `json:"description" doc:"Description of a custom role"`
	Base        *string  `json:"base" nullable:"true" doc:"Predefined role the custom role started from"`
	Permissions []string `json:"permissions" doc:"Permissions of the role"`
	Predefined  bool     `json:"predefined" doc:"Whether the role is predefined and read-only"`
	Implicit    bool     `json:"implicit" doc:"Implied on every member's self and not grantable"`
	Bindings    int64    `json:"bindings" doc:"Bindings that use the role"`
}

type RolePath struct {
	Role string `path:"role" pattern:"^[a-z0-9-]{1,64}$" doc:"Slug of the role"`
}

type RoleInput struct {
	Slug        string   `json:"slug" pattern:"^[a-z0-9-]{1,64}$" doc:"Lowercase letters, digits and hyphens, 1 to 64 characters; cannot change later or match a predefined role"`
	Name        string   `json:"name" minLength:"1" maxLength:"200" doc:"Name"`
	Description string   `json:"description,omitempty" maxLength:"1000" doc:"Description"`
	Base        string   `json:"base,omitempty" pattern:"^[a-z0-9-]{1,64}$" doc:"Predefined role the permissions started from"`
	Permissions []string `json:"permissions" uniqueItems:"true" doc:"Permissions of the registry; system permissions are not allowed"`
}

type RolePatch struct {
	Name        *string  `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"New name"`
	Description *string  `json:"description,omitempty" maxLength:"1000" doc:"New description"`
	Permissions []string `json:"permissions,omitempty" uniqueItems:"true" doc:"New permissions, replacing the current ones"`
}

type RoleRequest struct {
	Body RoleInput
}

type RoleUpdate struct {
	RolePath
	Body RolePatch
}
