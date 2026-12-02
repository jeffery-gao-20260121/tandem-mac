package api

import (
	"log/slog"
	"net/http"
	"net/url"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/services"
)

const description = `Website API and health check of Tandem.

- The website API under /api/* uses the sign-in session: /api/auth/callback sets the session cookie, valid for 8 hours.
- Errors have the shape {"error": {"code": "…", "message": "…"}}.
- Plugin content sent to /lf/* is forwarded to Langfuse unchanged and is not part of this contract.`

type Options struct {
	Services *services.Services
	Secret   string
	Upstream Upstream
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
}

func New(o Options) *Server {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Tandem API", "0.1.0")
	config.Info.Description = description
	config.CreateHooks = nil
	config.DocsPath, config.OpenAPIPath, config.SchemasPath = "", "", ""
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{"session": {Type: "apiKey", In: "cookie", Name: session}}
	public := humago.New(mux, config)
	h := &handlers{services: o.Services, cookies: seal(o.Secret)}
	secured := huma.NewGroup(public)
	secured.UseSimpleModifier(func(op *huma.Operation) { op.Security = []map[string][]string{{"session": {}}} })
	secured.UseMiddleware(h.authenticate(public))
	register(public, secured, h)
	mux.Handle(prefix+"/", forward(o.Upstream, o.Services))
	mux.HandleFunc("/", missing)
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
