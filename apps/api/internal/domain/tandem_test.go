package domain

import (
	"slices"
	"testing"
)

func TestSessionsDelete(t *testing.T) {
	permission, found := Catalog.Permission(SessionsDelete)
	if !found {
		t.Fatal("tandem.sessions.delete is not declared")
	}
	if !permission.Bindable(ScopeOrganization, PrincipalUser) || permission.Bindable(ScopeUnit, PrincipalUser) || permission.Bindable(ScopeOrganization, PrincipalKey) {
		t.Fatalf("bindable on %v to %v", permission.Scopes, permission.Principals)
	}
	if LevelUser.Carries(permission) || LevelOrganization.Carries(permission) {
		t.Fatal("a key can carry tandem.sessions.delete")
	}
	var holders []string
	for _, role := range Catalog.Roles {
		if slices.Contains(role.Permissions, SessionsDelete) {
			holders = append(holders, role.Slug)
		}
	}
	if !slices.Equal(holders, []string{RoleAdmin}) {
		t.Fatalf("held by %v", holders)
	}
	if !slices.Equal(Catalog.Impersonation, []string{SessionsDelete}) {
		t.Fatalf("impersonation holds %v", Catalog.Impersonation)
	}
}
