package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/elimity-com/scim"
	scimerrors "github.com/elimity-com/scim/errors"
	"github.com/elimity-com/scim/optional"
	"github.com/elimity-com/scim/schema"
	"github.com/go-chi/httprate"
	filter "github.com/scim2/filter-parser/v2"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

const (
	scimPrefix = "/scim"
	scimQuota  = 600
	scimCount  = "100"
	scimLimit  = 200
	enterprise = "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
)

var (
	titles     = []string{"title"}
	extensions = []string{"employeeNumber", "costCenter", "organization", "division"}
)

type users struct {
	services *services.Services
}

type groups struct {
	services *services.Services
}

func (h *handlers) scim(origin string) http.Handler {
	schema.SetAllowStringValues(true)
	config := scim.ServiceProviderConfig{
		AuthenticationSchemes: []scim.AuthenticationScheme{{
			Type: scim.AuthenticationTypeOauthBearerToken, Name: "OAuth Bearer Token", Primary: true,
			Description: "An organization API key that carries iam.scim, sent as Authorization: Bearer tdm_org_…",
		}},
		MaxResults:       scimLimit,
		SupportFiltering: true,
		SupportPatch:     true,
	}
	types := []scim.ResourceType{
		{
			ID: optional.NewString("User"), Name: "User", Endpoint: "/Users", Description: optional.NewString("Members of the organization"),
			Schema: schema.CoreUserSchema(), SchemaExtensions: []scim.SchemaExtension{{Schema: schema.ExtensionEnterpriseUser()}}, Handler: users{h.services},
		},
		{
			ID: optional.NewString("Group"), Name: "Group", Endpoint: "/Groups", Description: optional.NewString("Groups of the organization"),
			Schema: schema.CoreGroupSchema(), Handler: groups{h.services},
		},
	}
	server, _ := scim.NewServer(&scim.ServerArgs{ServiceProviderConfig: &config, ResourceTypes: types}, scim.WithBaseURL(strings.TrimRight(origin, "/")+scimPrefix+"/v2"))
	limiter := httprate.NewRateLimiter(scimQuota, time.Minute)
	return http.StripPrefix(scimPrefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/scim+json")
		scheme, secret, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		key, err := h.services.Authenticate(r.Context(), domain.Credential{Secret: strings.TrimSpace(secret), IP: address(r)})
		switch {
		case !strings.EqualFold(scheme, "Bearer") || errors.Is(err, domain.ErrInvalid):
			w.Header().Set("WWW-Authenticate", authenticate(`error="invalid_token"`))
			reject(w, scimerrors.ScimError{Status: http.StatusUnauthorized, Detail: "The API key is missing, invalid, revoked or expired"})
			return
		case err != nil:
			tag(r.Context(), "error", err.Error())
			reject(w, scimerrors.ScimError{Status: http.StatusServiceUnavailable, Detail: unavailable})
			return
		}
		tag(r.Context(), "key", key.ID)
		if err := h.services.Provisioning(r.Context(), key); err != nil {
			w.Header().Set("WWW-Authenticate", authenticate(`error="insufficient_scope", scope="`+domain.Scim+`"`))
			reject(w, translate(r.Context(), err))
			return
		}
		if limiter.OnLimit(w, r, key.ID) {
			reject(w, scimerrors.ScimError{Status: http.StatusTooManyRequests, Detail: "Too many requests"})
			return
		}
		if query := r.URL.Query(); !query.Has("count") {
			query.Set("count", scimCount)
			r.URL.RawQuery = query.Encode()
		}
		server.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, key)))
	}))
}

func reject(w http.ResponseWriter, failure scimerrors.ScimError) {
	encoded, _ := json.Marshal(failure)
	w.WriteHeader(failure.Status)
	_, _ = w.Write(encoded)
}

func translate(ctx context.Context, err error) scimerrors.ScimError {
	var detail domain.Reason
	message := err.Error()
	if errors.As(err, &detail) {
		message = detail.Message
	}
	switch {
	case errors.Is(err, domain.ErrMissing):
		return scimerrors.ScimError{Status: http.StatusNotFound, Detail: message}
	case errors.Is(err, domain.ErrConflict):
		return scimerrors.ScimError{Status: http.StatusConflict, ScimType: scimerrors.ScimTypeUniqueness, Detail: message}
	case errors.Is(err, domain.ErrInvalid):
		return scimerrors.ScimError{Status: http.StatusBadRequest, ScimType: scimerrors.ScimTypeInvalidValue, Detail: message}
	case errors.Is(err, domain.ErrForbidden):
		return scimerrors.ScimError{Status: http.StatusForbidden, Detail: message}
	}
	var failure scimerrors.ScimError
	if errors.As(err, &failure) {
		return failure
	}
	tag(ctx, "error", err.Error())
	return scimerrors.ScimError{Status: http.StatusInternalServerError, Detail: "Internal error"}
}

func page(query scim.ListRequestParams, name, external *string) models.ScimQuery {
	return models.ScimQuery{Name: name, External: external, Start: query.StartIndex, Count: query.Count}
}

func conditions(query scim.ListRequestParams, allowed ...string) (map[string]*string, error) {
	found := map[string]*string{}
	for _, name := range allowed {
		found[name] = nil
	}
	if query.FilterValidator == nil {
		return found, nil
	}
	var walk func(filter.Expression) bool
	walk = func(expression filter.Expression) bool {
		switch e := expression.(type) {
		case *filter.AttributeExpression:
			name := strings.ToLower(e.AttributePath.String())
			value, text := e.CompareValue.(string)
			if e.Operator != filter.EQ || !text || !slices.Contains(allowed, name) {
				return false
			}
			found[name] = &value
			return true
		case *filter.LogicalExpression:
			return e.Operator == filter.AND && walk(e.Left) && walk(e.Right)
		}
		return false
	}
	if !walk(query.FilterValidator.GetFilter()) {
		return nil, scimerrors.ScimErrorInvalidFilter
	}
	return found, nil
}

func project(r *http.Request, attributes scim.ResourceAttributes) scim.ResourceAttributes {
	query := r.URL.Query()
	names := func(parameter string) []string {
		var list []string
		for name := range strings.SplitSeq(query.Get(parameter), ",") {
			if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
				list = append(list, name)
			}
		}
		return list
	}
	top := func(name string) string {
		if strings.HasPrefix(name, "urn:") {
			if strings.HasPrefix(name, strings.ToLower(enterprise)) {
				return strings.ToLower(enterprise)
			}
			return name
		}
		head, _, _ := strings.Cut(name, ".")
		return head
	}
	if excluded := names("excludedAttributes"); len(excluded) > 0 {
		for key := range attributes {
			if slices.ContainsFunc(excluded, func(name string) bool { return name == strings.ToLower(key) }) {
				delete(attributes, key)
			}
		}
	}
	if kept := names("attributes"); len(kept) > 0 {
		for key := range attributes {
			if !slices.ContainsFunc(kept, func(name string) bool { return top(name) == strings.ToLower(key) }) {
				delete(attributes, key)
			}
		}
	}
	return attributes
}

func external(value *string) optional.String {
	if value == nil {
		return optional.String{}
	}
	return optional.NewString(*value)
}

func userResource(r *http.Request, m models.Member) scim.Resource {
	attributes := scim.ResourceAttributes{
		"userName":    m.Email,
		"displayName": m.Name,
		"name":        map[string]any{"formatted": m.Name},
		"active":      m.Status == "active",
		"timezone":    m.Timezone,
		"emails":      []map[string]any{{"value": m.Email, "type": "work", "primary": true}},
	}
	for _, name := range titles {
		if value, found := m.Attributes[name]; found {
			attributes[name] = value
		}
	}
	extension := map[string]any{}
	if m.Unit != nil {
		extension["department"] = *m.Unit
	}
	if m.Manager != nil {
		extension["manager"] = map[string]any{"value": *m.Manager}
	}
	for _, name := range extensions {
		if value, found := m.Attributes[name]; found {
			extension[name] = value
		}
	}
	if len(extension) > 0 {
		attributes[enterprise] = extension
	}
	return scim.Resource{ID: m.Email, ExternalID: external(m.ExternalID), Attributes: project(r, attributes)}
}

func groupResource(r *http.Request, g models.Group) scim.Resource {
	members := make([]map[string]any, 0, len(g.Members))
	for _, member := range g.Members {
		members = append(members, map[string]any{"value": member.Email, "display": member.Name, "type": "User"})
	}
	attributes := scim.ResourceAttributes{"displayName": g.Name, "members": members}
	return scim.Resource{ID: strconv.FormatInt(g.ID, 10), ExternalID: external(g.ExternalID), Attributes: project(r, attributes)}
}

func text(value any) *string {
	if piece, ok := value.(string); ok {
		return &piece
	}
	return nil
}

func record(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func person(attributes scim.ResourceAttributes) models.ScimUser {
	user := models.ScimUser{Attributes: map[string]*string{}}
	if email := text(attributes["userName"]); email != nil {
		user.Email = *email
	}
	user.Name = naming(attributes)
	if id, present := attributes["externalId"]; present {
		user.ExternalID = models.Nullable[string]{Sent: true, Null: text(id) == nil}
		if value := text(id); value != nil {
			user.ExternalID.Value = *value
		}
	}
	if active, ok := attributes["active"].(bool); ok {
		user.Active = &active
	}
	user.Timezone = text(attributes["timezone"])
	for _, name := range titles {
		if value := text(attributes[name]); value != nil {
			user.Attributes[name] = value
		}
	}
	extension := record(attributes[enterprise])
	user.Department = text(extension["department"])
	if manager := record(extension["manager"]); manager != nil {
		user.Manager = models.Nullable[string]{Sent: true, Null: text(manager["value"]) == nil}
		if value := text(manager["value"]); value != nil {
			user.Manager.Value = *value
		}
	}
	for _, name := range extensions {
		if value := text(extension[name]); value != nil {
			user.Attributes[name] = value
		}
	}
	return user
}

func naming(attributes scim.ResourceAttributes) *string {
	if name := text(attributes["displayName"]); name != nil && strings.TrimSpace(*name) != "" {
		return name
	}
	name := record(attributes["name"])
	if formatted := text(name["formatted"]); formatted != nil && strings.TrimSpace(*formatted) != "" {
		return formatted
	}
	given, family := text(name["givenName"]), text(name["familyName"])
	if full := strings.TrimSpace(strings.Join([]string{deref(given), deref(family)}, " ")); full != "" {
		return &full
	}
	return nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (u users) Create(r *http.Request, attributes scim.ResourceAttributes) (scim.Resource, error) {
	member, err := u.services.SyncMember(r.Context(), caller(r.Context()), person(attributes), true)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return userResource(r, member), nil
}

func (u users) Get(r *http.Request, id string) (scim.Resource, error) {
	member, err := u.services.SyncedMember(r.Context(), caller(r.Context()), id)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return userResource(r, member), nil
}

func (u users) GetAll(r *http.Request, query scim.ListRequestParams) (scim.Page, error) {
	found, err := conditions(query, "username", "externalid")
	if err != nil {
		return scim.Page{}, err
	}
	members, total, err := u.services.SyncedMembers(r.Context(), caller(r.Context()), page(query, found["username"], found["externalid"]))
	if err != nil {
		return scim.Page{}, translate(r.Context(), err)
	}
	resources := make([]scim.Resource, 0, len(members))
	for _, member := range members {
		resources = append(resources, userResource(r, member))
	}
	return scim.Page{TotalResults: int(total), Resources: resources}, nil
}

func (u users) Replace(r *http.Request, id string, attributes scim.ResourceAttributes) (scim.Resource, error) {
	user := person(attributes)
	if !strings.EqualFold(user.Email, id) {
		return scim.Resource{}, scimerrors.ScimErrorMutability
	}
	member, err := u.services.SyncMember(r.Context(), caller(r.Context()), user, false)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return userResource(r, member), nil
}

func (u users) Delete(r *http.Request, id string) error {
	if err := u.services.UnsyncMember(r.Context(), caller(r.Context()), id); err != nil {
		return translate(r.Context(), err)
	}
	return nil
}

func (u users) Patch(r *http.Request, id string, operations []scim.PatchOperation) (scim.Resource, error) {
	user := models.ScimUser{Email: id, Attributes: map[string]*string{}}
	for _, operation := range operations {
		if err := change(&user, operation); err != nil {
			return scim.Resource{}, err
		}
	}
	member, err := u.services.SyncMember(r.Context(), caller(r.Context()), user, false)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return userResource(r, member), nil
}

func change(user *models.ScimUser, operation scim.PatchOperation) error {
	removed := operation.Op == scim.PatchOperationRemove
	if operation.Path == nil {
		values := record(operation.Value)
		if removed || values == nil {
			return scimerrors.ScimErrorNoTarget
		}
		patch := person(values)
		if patch.Email != "" && !strings.EqualFold(patch.Email, user.Email) {
			return scimerrors.ScimErrorMutability
		}
		merge(user, patch, values)
		return nil
	}
	path := operation.Path.AttributePath
	name := strings.ToLower(path.AttributeName)
	if path.URIPrefix != nil && !strings.EqualFold(path.URI(), enterprise) {
		return nil
	}
	value := operation.Value
	if path.URIPrefix != nil {
		switch {
		case name == "department":
			user.Department = text(value)
		case name == "manager":
			manager := text(value)
			if object := record(value); object != nil {
				manager = text(object["value"])
			}
			user.Manager = models.Nullable[string]{Sent: true, Null: removed || manager == nil}
			if manager != nil && !removed {
				user.Manager.Value = *manager
			}
		case slices.ContainsFunc(extensions, func(n string) bool { return strings.EqualFold(n, name) }):
			user.Attributes[canonical(extensions, name)] = absent(removed, value)
		}
		return nil
	}
	switch {
	case name == "username":
		if email := text(value); removed || email == nil || !strings.EqualFold(*email, user.Email) {
			return scimerrors.ScimErrorMutability
		}
	case name == "displayname" || name == "name":
		if removed {
			return nil
		}
		switch {
		case name == "name" && path.SubAttribute == nil:
			user.Name = naming(scim.ResourceAttributes{"name": value})
		case name == "name" && !strings.EqualFold(path.SubAttributeName(), "formatted"):
		case text(value) != nil && strings.TrimSpace(*text(value)) != "":
			user.Name = text(value)
		}
	case name == "active":
		if active, ok := value.(bool); ok && !removed {
			user.Active = &active
		}
	case name == "timezone":
		if !removed {
			user.Timezone = text(value)
		}
	case name == "externalid":
		user.ExternalID = models.Nullable[string]{Sent: true, Null: removed || text(value) == nil}
		if piece := text(value); piece != nil && !removed {
			user.ExternalID.Value = *piece
		}
	case slices.Contains(titles, name):
		user.Attributes[name] = absent(removed, value)
	}
	return nil
}

func merge(user *models.ScimUser, patch models.ScimUser, values map[string]any) {
	if patch.Name != nil {
		user.Name = patch.Name
	}
	if patch.ExternalID.Sent {
		user.ExternalID = patch.ExternalID
	}
	if patch.Active != nil {
		user.Active = patch.Active
	}
	if patch.Timezone != nil {
		user.Timezone = patch.Timezone
	}
	if patch.Department != nil {
		user.Department = patch.Department
	}
	if patch.Manager.Sent {
		user.Manager = patch.Manager
	}
	for name, value := range patch.Attributes {
		user.Attributes[name] = value
	}
	for key, value := range record(values[enterprise]) {
		if strings.EqualFold(key, "manager") && value == nil {
			user.Manager = models.Nullable[string]{Sent: true, Null: true}
		}
	}
}

func canonical(names []string, name string) string {
	index := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, name) })
	return names[index]
}

func absent(removed bool, value any) *string {
	if removed {
		return nil
	}
	if piece := text(value); piece != nil {
		return piece
	}
	return new("")
}

func (g groups) Create(r *http.Request, attributes scim.ResourceAttributes) (scim.Resource, error) {
	group, err := g.services.SyncGroup(r.Context(), caller(r.Context()), "", team(attributes))
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return groupResource(r, group), nil
}

func (g groups) Get(r *http.Request, id string) (scim.Resource, error) {
	group, err := g.services.SyncedGroup(r.Context(), caller(r.Context()), id)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return groupResource(r, group), nil
}

func (g groups) GetAll(r *http.Request, query scim.ListRequestParams) (scim.Page, error) {
	found, err := conditions(query, "displayname", "externalid")
	if err != nil {
		return scim.Page{}, err
	}
	list, total, err := g.services.SyncedGroups(r.Context(), caller(r.Context()), page(query, found["displayname"], found["externalid"]))
	if err != nil {
		return scim.Page{}, translate(r.Context(), err)
	}
	resources := make([]scim.Resource, 0, len(list))
	for _, group := range list {
		resources = append(resources, groupResource(r, group))
	}
	return scim.Page{TotalResults: int(total), Resources: resources}, nil
}

func (g groups) Replace(r *http.Request, id string, attributes scim.ResourceAttributes) (scim.Resource, error) {
	input := team(attributes)
	if input.Members == nil {
		input.Members = &[]string{}
	}
	group, err := g.services.SyncGroup(r.Context(), caller(r.Context()), id, input)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return groupResource(r, group), nil
}

func (g groups) Delete(r *http.Request, id string) error {
	if err := g.services.UnsyncGroup(r.Context(), caller(r.Context()), id); err != nil {
		return translate(r.Context(), err)
	}
	return nil
}

func (g groups) Patch(r *http.Request, id string, operations []scim.PatchOperation) (scim.Resource, error) {
	var input models.ScimGroup
	for _, operation := range operations {
		regroup(&input, operation)
	}
	group, err := g.services.SyncGroup(r.Context(), caller(r.Context()), id, input)
	if err != nil {
		return scim.Resource{}, translate(r.Context(), err)
	}
	return groupResource(r, group), nil
}

func team(attributes scim.ResourceAttributes) models.ScimGroup {
	group := models.ScimGroup{Name: text(attributes["displayName"])}
	if id, present := attributes["externalId"]; present {
		group.ExternalID = models.Nullable[string]{Sent: true, Null: text(id) == nil}
		if value := text(id); value != nil {
			group.ExternalID.Value = *value
		}
	}
	if members, present := attributes["members"]; present {
		group.Members = new(values(members))
	}
	return group
}

func values(members any) []string {
	var emails []string
	list, _ := members.([]any)
	for _, item := range list {
		if value := text(record(item)["value"]); value != nil {
			emails = append(emails, *value)
		}
	}
	return emails
}

func regroup(group *models.ScimGroup, operation scim.PatchOperation) {
	removed := operation.Op == scim.PatchOperationRemove
	if operation.Path == nil {
		patch := team(record(operation.Value))
		if patch.Name != nil {
			group.Name = patch.Name
		}
		if patch.ExternalID.Sent {
			group.ExternalID = patch.ExternalID
		}
		switch {
		case patch.Members != nil && operation.Op == scim.PatchOperationReplace:
			group.Members = patch.Members
		case patch.Members != nil:
			group.Add = append(group.Add, *patch.Members...)
		}
		return
	}
	switch strings.ToLower(operation.Path.AttributePath.AttributeName) {
	case "displayname":
		if !removed {
			group.Name = text(operation.Value)
		}
	case "externalid":
		group.ExternalID = models.Nullable[string]{Sent: true, Null: removed || text(operation.Value) == nil}
		if piece := text(operation.Value); piece != nil && !removed {
			group.ExternalID.Value = *piece
		}
	case "members":
		targets := values(operation.Value)
		if expression, ok := operation.Path.ValueExpression.(*filter.AttributeExpression); ok && expression.Operator == filter.EQ {
			if value := text(expression.CompareValue); value != nil {
				targets = append(targets, *value)
			}
		}
		switch {
		case removed && len(targets) == 0:
			group.Members = &[]string{}
		case removed:
			group.Remove = append(group.Remove, targets...)
		case operation.Op == scim.PatchOperationReplace:
			group.Members = &targets
		default:
			group.Add = append(group.Add, targets...)
		}
	}
}
