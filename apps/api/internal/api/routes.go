package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

var descriptions = map[string]string{
	"200": "OK",
	"204": "No content",
	"302": "Redirect",
	"400": "Invalid request",
	"401": "Not signed in, session expired or account deactivated",
	"403": "Forbidden",
	"404": "Not found",
	"500": "Internal error",
	"503": "A dependency is unavailable",
}

func init() {
	huma.DefaultArrayNullable = false
}

func register(public, secured huma.API, h *handlers) {
	huma.Register(public, huma.Operation{OperationID: "health", Method: http.MethodGet, Path: "/healthz", Summary: "Health of the database and Langfuse", Tags: []string{"health"}}, h.Health)

	auth := []string{"auth"}
	huma.Register(public, huma.Operation{OperationID: "login", Method: http.MethodGet, Path: "/api/auth/login", Summary: "Redirect to the Microsoft Entra sign-in", Tags: auth, DefaultStatus: http.StatusFound, Errors: []int{500}}, h.Login)
	huma.Register(public, huma.Operation{OperationID: "callback", Method: http.MethodGet, Path: "/api/auth/callback", Summary: "Entra sign-in callback: creates the session and returns to the page before the sign-in; people not on the roster or deactivated go to /pending", Tags: auth, DefaultStatus: http.StatusFound, Errors: []int{400, 500, 503}}, h.Callback)
	huma.Register(public, huma.Operation{OperationID: "logout", Method: http.MethodPost, Path: "/api/auth/logout", Summary: "Sign out", Tags: auth, DefaultStatus: http.StatusNoContent, Errors: []int{403}}, h.Logout)

	conversations := []string{"conversations"}
	huma.Register(secured, huma.Operation{OperationID: "list-conversations", Method: http.MethodGet, Path: "/api/admin/conversations", Summary: "Sessions of one employee in a period (admin)", Tags: conversations, Errors: []int{400, 401, 403, 404, 503}}, h.ListConversations)
	huma.Register(secured, huma.Operation{OperationID: "get-conversation", Method: http.MethodGet, Path: "/api/admin/conversations/{session}", Summary: "Prompts, answers and tool calls of each turn in a session, audited (admin)", Tags: conversations, Errors: []int{401, 403, 404, 503}}, h.GetConversation)
	huma.Register(secured, huma.Operation{OperationID: "get-thinking", Method: http.MethodGet, Path: "/api/admin/conversations/{session}/turns/{turn}/thinking", Summary: "Thinking of the main agent in one turn, audited (admin)", Tags: conversations, Errors: []int{400, 401, 403, 404, 503}}, h.GetThinking)

	spec := public.OpenAPI()
	health := spec.Paths["/healthz"].Get
	health.Responses["503"] = &huma.Response{Content: health.Responses["200"].Content}
	describe(spec)
}

func describe(spec *huma.OpenAPI) {
	for _, item := range spec.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			delete(op.Responses, "422")
			delete(op.Responses, "default")
			for status, response := range op.Responses {
				if text, ok := descriptions[status]; ok {
					response.Description = text
				}
			}
		}
	}
}
