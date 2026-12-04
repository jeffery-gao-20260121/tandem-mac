package services

import (
	"context"
	"encoding/hex"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

type issue struct {
	level        domain.Level
	organization string
	email        string
	parent       string
	creator      string
	actor        domain.Actor
	allowed      func(string) bool
	input        models.KeyInput
}

func (s *Services) Authenticate(ctx context.Context, credential domain.Credential) (domain.Key, error) {
	if !domain.IsKey(credential.Secret) {
		return domain.Key{}, domain.ErrInvalid
	}
	digest := domain.Digest(credential.Secret)
	index := hex.EncodeToString(digest)
	key, cached := s.callers.Get(index)
	if !cached {
		row, err := s.store.Caller(ctx, digest)
		if repositories.Missing(err) {
			return domain.Key{}, domain.ErrInvalid
		}
		if err != nil {
			return domain.Key{}, fmt.Errorf("verify the key: %w", err)
		}
		key = domain.Key{ID: row.ID, Level: domain.Level(row.Level), Organization: plain(row.Organization), Email: plain(row.Email), Permissions: row.Permissions, Expires: row.Expires}
		s.callers.Add(index, key)
	}
	if key.Expires != nil && !s.now().Before(*key.Expires) {
		return domain.Key{}, domain.ErrInvalid
	}
	s.touch(ctx, key.ID, credential.IP, func(ctx context.Context, address *netip.Addr) error {
		return s.store.TouchKey(ctx, schemas.TouchKeyParams{ID: key.ID, IP: address})
	})
	return key, nil
}

func (s *Services) Describe(key domain.Key) models.Caller {
	return models.Caller{Level: string(key.Level), Organization: optional(key.Organization), Email: optional(key.Email), Permissions: key.Permissions, Expires: key.Expires}
}

func (s *Services) MyKeys(ctx context.Context, viewer domain.Viewer, in models.KeysInput) (models.Page[models.Key], error) {
	return keyCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.keys.export"}, func() ([]models.Key, error) {
		if err := s.self(ctx, viewer, domain.KeysWrite); err != nil {
			return nil, err
		}
		return s.keys(ctx, schemas.KeysParams{Levels: []string{string(domain.LevelUser)}, Organization: &viewer.Organization, Email: &viewer.Email})
	})
}

func (s *Services) CreateMyKey(ctx context.Context, viewer domain.Viewer, in models.KeyInput) (models.IssuedKey, error) {
	if err := s.own(ctx, viewer, domain.KeysWrite); err != nil {
		return models.IssuedKey{}, err
	}
	entitlements, err := s.entitlements(ctx, viewer)
	if err != nil {
		return models.IssuedKey{}, err
	}
	organizational := cover(entitlements, domain.KeysWrite).Whole
	allowed := func(name string) bool {
		permission, _ := domain.Catalog.Permission(name)
		return permission.Exclusive() && organizational || !cover(entitlements, name).Empty()
	}
	return s.issue(ctx, issue{level: domain.LevelUser, organization: viewer.Organization, email: viewer.Email, creator: viewer.Email, actor: viewer, allowed: allowed, input: in})
}

func (s *Services) RevokeMyKey(ctx context.Context, viewer domain.Viewer, in models.KeyPath) error {
	if err := s.own(ctx, viewer, domain.KeysWrite); err != nil {
		return err
	}
	return s.revoke(ctx, viewer, in, func(key schemas.KeyRow) bool {
		return key.Level == schemas.LevelUser && plain(key.Organization) == viewer.Organization && plain(key.Email) == viewer.Email
	})
}

func (s *Services) OrganizationKeys(ctx context.Context, viewer domain.Viewer, in models.KeysInput) (models.Page[models.Key], error) {
	return keyCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "iam.keys.export"}, func() ([]models.Key, error) {
		if err := s.can(ctx, viewer, domain.KeysWrite, domain.Target{}); err != nil {
			return nil, err
		}
		return s.keys(ctx, schemas.KeysParams{Levels: []string{string(domain.LevelOrganization), string(domain.LevelUser)}, Organization: &viewer.Organization})
	})
}

func (s *Services) CreateOrganizationKey(ctx context.Context, actor domain.Actor, organization string, in models.KeyInput) (models.IssuedKey, error) {
	order := issue{level: domain.LevelOrganization, organization: organization, actor: actor, input: in}
	switch actor := actor.(type) {
	case domain.Viewer:
		if actor.Organization != organization {
			return models.IssuedKey{}, domain.ErrForbidden
		}
		entitlements, err := s.entitlements(ctx, actor)
		if err != nil {
			return models.IssuedKey{}, err
		}
		if !cover(entitlements, domain.KeysWrite).Whole {
			return models.IssuedKey{}, domain.Denial{Permission: domain.KeysWrite}
		}
		order.creator = actor.Label()
		order.allowed = func(name string) bool {
			permission, _ := domain.Catalog.Permission(name)
			return permission.Exclusive() || cover(entitlements, name).Whole
		}
	case domain.Key:
		if err := s.can(ctx, actor, domain.Keys, domain.Target{}); err != nil {
			return models.IssuedKey{}, err
		}
		order.parent, order.allowed = actor.ID, func(string) bool { return true }
	default:
		return models.IssuedKey{}, domain.ErrForbidden
	}
	if _, err := s.store.Organization(ctx, organization); repositories.Missing(err) {
		return models.IssuedKey{}, domain.Missing("Organization not found")
	} else if err != nil {
		return models.IssuedKey{}, fmt.Errorf("find the organization: %w", err)
	}
	return s.issue(ctx, order)
}

func (s *Services) CreateMemberKey(ctx context.Context, key domain.Key, in models.MemberKeyRequest) (models.IssuedKey, error) {
	if key.Level != domain.LevelOrganization || key.Organization != in.Organization {
		return models.IssuedKey{}, domain.Forbidden("The key cannot create keys in this organization")
	}
	if err := s.can(ctx, key, domain.KeysWrite, domain.Target{}); err != nil {
		return models.IssuedKey{}, err
	}
	member, err := s.member(ctx, in.Organization, strings.ToLower(in.Email))
	if err != nil {
		return models.IssuedKey{}, err
	}
	if member.Member.Status != schemas.StatusActive {
		return models.IssuedKey{}, domain.Missing("The member is inactive")
	}
	return s.issue(ctx, issue{level: domain.LevelUser, organization: in.Organization, email: member.Member.Email, parent: key.ID, actor: key, allowed: key.Holds, input: in.Body})
}

func (s *Services) RevokeOrganizationKey(ctx context.Context, viewer domain.Viewer, in models.KeyPath) error {
	if err := s.can(ctx, viewer, domain.KeysWrite, domain.Target{}); err != nil {
		return err
	}
	return s.revoke(ctx, viewer, in, func(key schemas.KeyRow) bool {
		return key.Level != schemas.LevelSystem && plain(key.Organization) == viewer.Organization
	})
}

func (s *Services) SystemKeys(ctx context.Context, viewer domain.Viewer, in models.KeysInput) (models.Page[models.Key], error) {
	return keyCatalog.browse(ctx, s, browsing{viewer: viewer, input: in, action: "system.keys.export"}, func() ([]models.Key, error) {
		if err := operate(viewer); err != nil {
			return nil, err
		}
		return s.keys(ctx, schemas.KeysParams{Levels: []string{string(domain.LevelSystem), string(domain.LevelOrganization)}})
	})
}

func (s *Services) CreateSystemKey(ctx context.Context, actor domain.Actor, in models.KeyInput) (models.IssuedKey, error) {
	if err := operate(actor); err != nil {
		return models.IssuedKey{}, err
	}
	return s.issue(ctx, issue{level: domain.LevelSystem, creator: actor.Label(), actor: actor, allowed: func(string) bool { return true }, input: in})
}

func (s *Services) RevokeSystemKey(ctx context.Context, viewer domain.Viewer, in models.KeyPath) error {
	if err := operate(viewer); err != nil {
		return err
	}
	return s.revoke(ctx, viewer, in, func(key schemas.KeyRow) bool {
		return key.Level != schemas.LevelUser
	})
}

func (s *Services) RevokeKey(ctx context.Context, key domain.Key, in models.KeyPath) error {
	var allowed func(schemas.KeyRow) bool
	switch key.Level {
	case domain.LevelSystem:
		if err := s.can(ctx, key, domain.Keys, domain.Target{}); err != nil {
			return err
		}
		allowed = func(row schemas.KeyRow) bool { return row.Level == schemas.LevelOrganization }
	case domain.LevelOrganization:
		if err := s.can(ctx, key, domain.KeysWrite, domain.Target{}); err != nil {
			return err
		}
		allowed = func(row schemas.KeyRow) bool {
			return row.Level == schemas.LevelUser && plain(row.Organization) == key.Organization
		}
	default:
		return domain.Forbidden("User keys cannot revoke keys")
	}
	return s.revoke(ctx, key, in, allowed)
}

func operate(actor domain.Actor) error {
	switch actor := actor.(type) {
	case domain.System:
		return nil
	case domain.Viewer:
		if actor.Admin {
			return nil
		}
	}
	return domain.Forbidden("Only the administrator can do this")
}

func (s *Services) issue(ctx context.Context, order issue) (models.IssuedKey, error) {
	permissions := slices.Clone(order.input.Permissions)
	slices.Sort(permissions)
	permissions = slices.Compact(permissions)
	for _, name := range permissions {
		permission, found := domain.Catalog.Permission(name)
		switch {
		case !found || !order.level.Carries(permission):
			return models.IssuedKey{}, domain.Invalid(fmt.Sprintf("%s is not a permission %s keys can carry", name, order.level))
		case !order.allowed(name):
			return models.IssuedKey{}, domain.Denial{Permission: name}
		}
	}
	var expires *time.Time
	switch days := order.input.Days; {
	case days != nil:
		if *days < 1 || *days > domain.MaximumKeyDays {
			return models.IssuedKey{}, domain.Invalid(fmt.Sprintf("expires_in_days must be between 1 and %d", domain.MaximumKeyDays))
		}
		moment := s.now().Add(time.Duration(*days) * 24 * time.Hour).UTC().Truncate(time.Second)
		expires = &moment
	case order.level != domain.LevelSystem:
		return models.IssuedKey{}, domain.Invalid("expires_in_days is required for organization and user keys")
	}
	if strings.TrimSpace(order.input.Name) == "" {
		return models.IssuedKey{}, domain.Invalid("The name is required")
	}
	secret := domain.Mint(order.level)
	var id string
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		var err error
		id, err = q.CreateKey(ctx, schemas.CreateKeyParams{
			Level:        schemas.Level(order.level),
			Organization: optional(order.organization),
			Email:        optional(order.email),
			Name:         order.input.Name,
			Hash:         domain.Digest(secret),
			Hint:         domain.Hint(secret),
			Permissions:  permissions,
			Expires:      expires,
			Parent:       optional(order.parent),
			Creator:      optional(order.creator),
		})
		if err != nil {
			return err
		}
		action := "iam.keys.create"
		if order.level == domain.LevelSystem {
			action = "system.keys.create"
		}
		details := map[string]any{"level": order.level, "name": order.input.Name, "email": optional(order.email), "permissions": permissions, "expires_at": expires}
		return record(ctx, q, audit{organization: order.organization, actor: order.actor, action: action, kind: "key", target: id, details: details})
	})
	if err != nil {
		return models.IssuedKey{}, fmt.Errorf("create the key: %w", err)
	}
	return models.IssuedKey{ID: id, Key: secret, Permissions: permissions, Expires: expires}, nil
}

func (s *Services) revoke(ctx context.Context, actor domain.Actor, in models.KeyPath, allowed func(schemas.KeyRow) bool) error {
	var digest []byte
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		key, err := q.Key(ctx, in.ID)
		if repositories.Missing(err) {
			return domain.Missing("API key not found")
		}
		if err != nil {
			return err
		}
		if !allowed(key) {
			return domain.Forbidden("This key cannot be revoked here")
		}
		if key.Revoked != nil {
			return nil
		}
		if err := q.RevokeKey(ctx, in.ID); err != nil {
			return err
		}
		digest = key.Hash
		action := "iam.keys.revoke"
		if key.Level == schemas.LevelSystem {
			action = "system.keys.revoke"
		}
		return record(ctx, q, audit{organization: plain(key.Organization), actor: actor, action: action, kind: "key", target: in.ID})
	})
	if err != nil {
		return fmt.Errorf("revoke the key: %w", err)
	}
	if digest != nil {
		s.callers.Remove(hex.EncodeToString(digest))
	}
	return nil
}

func (s *Services) keys(ctx context.Context, filter schemas.KeysParams) ([]models.Key, error) {
	rows, err := s.store.Keys(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list keys: %w", err)
	}
	list := make([]models.Key, 0, len(rows))
	for _, row := range rows {
		list = append(list, models.Key{
			ID:           row.ID,
			Level:        string(row.Level),
			Organization: row.Organization,
			Email:        row.Email,
			Name:         row.Name,
			Hint:         row.Hint,
			Permissions:  row.Permissions,
			Creator:      row.Creator,
			Parent:       row.Parent,
			Created:      row.Created,
			Expires:      row.Expires,
			Used:         row.Seen,
		})
	}
	return list, nil
}

var keyCatalog = catalog[models.Key]{
	key: func(k models.Key) string { return k.ID },
	sorts: map[string]func(models.Key) any{
		"name":       func(k models.Key) any { return k.Name },
		"created_at": func(k models.Key) any { return k.Created },
		"expires_at": func(k models.Key) any { return k.Expires },
		"used_at":    func(k models.Key) any { return k.Used },
	},
	filters: map[string]func(models.Key) []string{
		"level":      func(k models.Key) []string { return one(k.Level) },
		"permission": func(k models.Key) []string { return k.Permissions },
	},
	search: []func(models.Key) string{
		func(k models.Key) string { return k.Name },
		func(k models.Key) string { return k.Hint },
		func(k models.Key) string { return plain(k.Email) },
		func(k models.Key) string { return plain(k.Creator) },
	},
}
