package services

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/repositories"
	"github.com/mspbots/tandem/apps/api/internal/schemas"
)

func (s *Services) Consent(ctx context.Context, viewer domain.Viewer, in models.AuthorizationInput) (models.Callback, error) {
	if err := s.own(ctx, viewer, domain.TokensWrite); err != nil {
		return models.Callback{}, err
	}
	switch {
	case in.Client != domain.Client:
		return models.Callback{}, domain.Invalid("Unknown client_id")
	case !domain.Loopback(in.Redirect):
		return models.Callback{}, domain.Invalid("redirect_uri must be a loopback address: http on 127.0.0.1, [::1] or localhost")
	case in.Method != domain.ChallengeMethod:
		return models.Callback{}, domain.Invalid("code_challenge_method must be S256")
	}
	code := domain.MintCode()
	now := s.now()
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		err := q.CreateAuthorization(ctx, schemas.CreateAuthorizationParams{
			Hash: domain.Digest(code), Organization: viewer.Organization, Member: viewer.Member, Client: in.Client, Redirect: in.Redirect, Challenge: in.Challenge,
			Expires: now.Add(domain.CodeLifetime), Now: now,
		})
		if err != nil {
			return fmt.Errorf("create the authorization code: %w", err)
		}
		return record(ctx, q, audit{organization: viewer.Organization, actor: viewer, action: "tandem.tokens.create", kind: "member", target: viewer.Member, details: map[string]string{"client": in.Client}})
	})
	if err != nil {
		return models.Callback{}, err
	}
	location, _ := url.Parse(in.Redirect)
	query := location.Query()
	query.Set("code", code)
	if in.State != "" {
		query.Set("state", in.State)
	}
	location.RawQuery = query.Encode()
	return models.Callback{Location: location.String()}, nil
}

func (s *Services) redeem(ctx context.Context, in models.TokenInput) (models.Grant, error) {
	if in.Code == "" || in.Redirect == "" || in.Verifier == "" {
		return models.Grant{}, domain.Refusal{Code: "invalid_request", Message: "code, redirect_uri and code_verifier are required"}
	}
	digest := domain.Digest(in.Code)
	now := s.now()
	var grant models.Grant
	var refusal error
	err := s.store.Transact(ctx, func(q schemas.Querier) error {
		row, err := q.Authorization(ctx, digest)
		if repositories.Missing(err) {
			refusal = domain.Refusal{Code: "invalid_grant", Message: "The authorization code is wrong"}
			return nil
		}
		if err != nil {
			return err
		}
		if row.Used == nil {
			if err := q.UseAuthorization(ctx, schemas.UseAuthorizationParams{Hash: digest, Used: now}); err != nil {
				return err
			}
		}
		code := domain.Code{Client: row.Client, Redirect: row.Redirect, Challenge: row.Challenge, Expires: row.Expires, Used: row.Used}
		if refusal = code.Redeem(domain.Redemption{Client: in.Client, Redirect: in.Redirect, Verifier: in.Verifier}, now); refusal != nil {
			return nil
		}
		if !row.Usable {
			refusal = domain.Refusal{Code: "invalid_grant", Message: "The member or the organization is inactive"}
			return nil
		}
		grant, err = award(ctx, q, domain.Holder{Organization: row.Organization, Member: row.Member, Email: row.Email})
		return err
	})
	if err != nil {
		return models.Grant{}, fmt.Errorf("redeem the authorization code: %w", err)
	}
	return grant, refusal
}

func award(ctx context.Context, q schemas.Querier, holder domain.Holder) (models.Grant, error) {
	token := domain.MintToken()
	if _, err := q.CreateToken(ctx, schemas.CreateTokenParams{Organization: holder.Organization, Member: holder.Member, Hash: domain.Digest(token), Hint: domain.Hint(token)}); err != nil {
		return models.Grant{}, err
	}
	return models.Grant{Token: token, Type: "Bearer", Email: holder.Email}, nil
}
