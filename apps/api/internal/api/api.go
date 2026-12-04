package api

import (
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/go-chi/httprate"
	"github.com/hashicorp/golang-lru/v2/expirable"

	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

const description = `Website API, plugin API, external application API and health check of Tandem.

- The website API under /api/* uses the session cookie set by /api/auth/callback, /api/auth/link or /api/auth/admin; a session lasts 8 hours. The administrator, signed in through /api/auth/admin, uses /api/system/* and enters an organization only by impersonating one of its active members (PUT /api/me/organization); its audited actions there carry actor admin and the member in details.
- The website API also takes organization and user API keys: Authorization: Bearer tdm_org_… or tdm_usr_…, without the rate limit of the external application API. An organization key acts for its organization without a member; a user key acts as its member with the permissions both hold, and when a system key issued it also on the member's own rights; system keys are refused. Audited actions through a key carry its ID in details.key.
- The plugin API (tag plugin) uses the personal token: Authorization: Bearer tdm_…; the plugin gets it through the device authorization of RFC 8628 for the public client tandem-plugin, POST /v1/device and POST /v1/token with form-encoded requests and RFC 6749 errors, after the member approves it with POST /api/me/device.
- The external application API (tag applications) uses API keys: Authorization: Bearer tdm_sys_…, tdm_org_… or tdm_usr_…, 60 requests per key per minute; the security requirement of each operation names the permission it needs.
- Permissions, roles, scopes, settings and labels are declared in the registry, GET /api/iam/registry.
- Request bodies may be compressed with Content-Encoding: gzip; size limits apply to the decompressed body.
- Errors have the shape {"error": {"code": "…", "message": "…"}}.
- The SCIM 2.0 API under /scim/v2 and plugin content sent to /lf/* are not part of this contract.`

type Options struct {
	Services *services.Services
	Secret   string
	Upstream Upstream
	Origin   string
	Web      string
	Log      *slog.Logger
}

type Upstream struct {
	URL           *url.URL
	Authorization string
	Public        string
}

type Server struct {
	API     huma.API
	Handler http.Handler
}

type handlers struct {
	services *services.Services
	cookies  cookies
	limiter  *httprate.RateLimiter
	guard    *httprate.RateLimiter
	devices  *httprate.RateLimiter
	streaks  *expirable.LRU[string, streak]
	registry huma.Registry
	events   map[string]*huma.Schema
}

func New(o Options) *Server {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Tandem API", "0.1.0")
	config.Info.Description = description
	config.CreateHooks = nil
	config.Formats["text/csv"] = spreadsheet
	config.Formats["application/x-www-form-urlencoded"] = form
	config.DocsPath, config.OpenAPIPath, config.SchemasPath = "", "", ""
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"session": {Type: "apiKey", In: "cookie", Name: sessionCookie, Description: "Session cookie of the website"},
		"key":     {Type: "http", Scheme: "bearer", Description: "API key: tdm_sys_, tdm_org_ or tdm_usr_, 32 random and 6 checksum characters in base62; the scopes of a requirement are the permissions it needs. The website API takes organization and user keys"},
		"token":   {Type: "http", Scheme: "bearer", Description: "Personal token of the plugin: tdm_ and 40 base62 characters"},
	}
	public := humago.New(mux, config)
	public.UseMiddleware(inflate(public))
	registry := public.OpenAPI().Components.Schemas
	h := &handlers{
		services: o.Services,
		cookies:  seal(o.Secret),
		limiter:  httprate.NewRateLimiter(keyQuota, time.Minute),
		guard:    httprate.NewRateLimiter(guardQuota, time.Minute),
		devices:  httprate.NewRateLimiter(deviceQuota, time.Minute),
		streaks:  expirable.NewLRU[string, streak](10_000, nil, lockout),
		registry: registry,
		events: map[string]*huma.Schema{
			"turn":    registry.Schema(reflect.TypeFor[models.TurnEvent](), false, ""),
			"session": registry.Schema(reflect.TypeFor[models.SessionEvent](), false, ""),
		},
	}
	signed := huma.NewGroup(public)
	signed.UseSimpleModifier(func(op *huma.Operation) { op.Security = []map[string][]string{{"session": {}}, {"key": {}}} })
	signed.UseMiddleware(h.authenticate(public))
	keyed := huma.NewGroup(public)
	keyed.UseMiddleware(h.authorize)
	register(public, signed, keyed, h)
	mux.Handle(prefix+"/", forward(o.Upstream, o.Services))
	mux.Handle(scimPrefix+"/", h.scim(o.Origin))
	mux.Handle("/", files(o.Web))
	guard := http.NewCrossOriginProtection()
	guard.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		refuse(w, http.StatusForbidden, "forbidden", "Cross-origin request rejected")
	}))
	return &Server{API: public, Handler: wrap(guard.Handler(mux), o.Log)}
}

func respond[T any](body T, err error) (*models.Output[T], error) {
	if err != nil {
		return nil, err
	}
	return &models.Output[T]{Body: body}, nil
}

func stored[T any](body T, created bool, err error) (*models.Stored[T], error) {
	if err != nil {
		return nil, err
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	return &models.Stored[T]{Status: status, Body: body}, nil
}

func secret[T any](body T, err error) (*models.Secret[T], error) {
	if err != nil {
		return nil, err
	}
	return &models.Secret[T]{CacheControl: "no-store", Body: body}, nil
}
