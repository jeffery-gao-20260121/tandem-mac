package models

type Binding struct {
	ID          int64    `json:"id" doc:"Binding ID"`
	Principal   string   `json:"principal" doc:"user:<member ID> or group:<slug>"`
	Name        string   `json:"name" doc:"Name of the member or the group"`
	Email       *string  `json:"email" nullable:"true" doc:"Email of the member, null for a group"`
	Size        *int64   `json:"size" nullable:"true" doc:"Members of the group, null for a user"`
	Role        string   `json:"role" doc:"Slug of the role"`
	Scope       string   `json:"scope" doc:"organization, unit:<slug path>, project:<slug>, or the relative self, unit and reports"`
	Source      string   `json:"source" enum:"manual,external" doc:"Who maintains the binding: the website, or an external application through the roles of the member"`
	Permissions []string `json:"permissions" doc:"Permissions of the role in effect on this scope for this principal"`
	Relation    *string  `json:"relation" nullable:"true" enum:"own,inherited,descendant" doc:"With node: own on the node, inherited from above it, or on a descendant; null without node"`
}

type BindingsInput struct {
	Node string `query:"node" doc:"organization, unit:<slug path> or project:<slug>: only bindings on it, above it and below it, each marked with its relation"`
	Window
	Sort          string   `query:"sort" enum:"principal,-principal,name,-name,role,-role,scope,-scope" doc:"Field to sort by, - in front for descending; in creation order when omitted"`
	Q             string   `query:"q" maxLength:"200" search:"principal,name,scope" doc:"Case-insensitive search in principal, name, scope"`
	Principal     []string `query:"principal" doc:"user:<member ID> or group:<slug>"`
	Role          []string `query:"role" facet:"true" doc:"Role slugs"`
	Scope         []string `query:"scope" doc:"Scopes such as unit:rd"`
	ScopeType     []string `query:"scope_type" enum:"organization,unit,project,self,reports" facet:"true" doc:"Type of the scope"`
	PrincipalType []string `query:"principal_type" enum:"user,group" facet:"true" doc:"user, group"`
	Relation      []string `query:"relation" enum:"own,inherited,descendant" facet:"true" doc:"With node only: own, inherited, descendant"`
}

type BindingInput struct {
	Principal string `json:"principal" maxLength:"300" doc:"user:<member ID> or group:<slug>"`
	Role      string `json:"role" pattern:"^[a-z0-9-]{1,64}$" doc:"Slug of a predefined or custom role"`
	Scope     string `json:"scope" maxLength:"800" doc:"organization, unit:<slug path>, project:<slug>, or the relative self, unit (the member's own unit) and reports (the member's reporting line)"`
}

type BindingRequest struct {
	Body BindingInput
}

type BindingPath struct {
	ID int64 `path:"id" doc:"Binding ID"`
}

type Principal struct {
	Principal string  `json:"principal" doc:"user:<member ID> or group:<slug>"`
	Name      string  `json:"name" doc:"Name of the member or the group"`
	Email     *string `json:"email" nullable:"true" doc:"Email of the member, null for a group"`
	Unit      *string `json:"unit" nullable:"true" doc:"Slug path of the member's unit, null for groups and unassigned members"`
	Size      *int64  `json:"size" nullable:"true" doc:"Members of the group, null for a user"`
}

type PrincipalsInput struct {
	Window
	Sort string   `query:"sort" enum:"name,-name,principal,-principal" default:"name" doc:"Field to sort by, - in front for descending; the principal breaks ties"`
	Q    string   `query:"q" maxLength:"200" search:"name,principal" doc:"Case-insensitive search in name, principal"`
	Type []string `query:"type" enum:"user,group" facet:"true" doc:"user, group"`
}
