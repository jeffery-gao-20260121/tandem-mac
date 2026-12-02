package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

var descriptions = map[string]string{
	"200": "成功",
	"204": "成功，没有响应体",
	"302": "跳转",
	"400": "请求无效",
	"401": "没有登录、会话过期或账号已停用",
	"403": "没有权限",
	"404": "资源不存在",
	"500": "内部错误",
	"503": "依赖不可用",
}

func init() {
	huma.DefaultArrayNullable = false
}

func register(public, secured huma.API, h *handlers) {
	huma.Register(public, huma.Operation{OperationID: "health", Method: http.MethodGet, Path: "/healthz", Summary: "统计库和 Langfuse 的健康检查", Tags: []string{"运维"}}, h.Health)

	auth := []string{"登录"}
	huma.Register(public, huma.Operation{OperationID: "login", Method: http.MethodGet, Path: "/api/auth/login", Summary: "跳转到 Microsoft Entra 登录", Tags: auth, DefaultStatus: http.StatusFound, Errors: []int{500}}, h.Login)
	huma.Register(public, huma.Operation{OperationID: "callback", Method: http.MethodGet, Path: "/api/auth/callback", Summary: "Entra 登录回调：建立会话后回到登录前的页面；名单外或已停用的人跳到 /pending", Tags: auth, DefaultStatus: http.StatusFound, Errors: []int{400, 500, 503}}, h.Callback)
	huma.Register(public, huma.Operation{OperationID: "logout", Method: http.MethodPost, Path: "/api/auth/logout", Summary: "退出登录", Tags: auth, DefaultStatus: http.StatusNoContent, Errors: []int{403}}, h.Logout)

	conversations := []string{"对话"}
	huma.Register(secured, huma.Operation{OperationID: "list-conversations", Method: http.MethodGet, Path: "/api/admin/conversations", Summary: "某个员工在一段时间里的会话（管理）", Tags: conversations, Errors: []int{400, 401, 403, 404, 503}}, h.ListConversations)
	huma.Register(secured, huma.Operation{OperationID: "get-conversation", Method: http.MethodGet, Path: "/api/admin/conversations/{session}", Summary: "一个会话每轮的提问、回答和工具调用，记入审计（管理）", Tags: conversations, Errors: []int{401, 403, 404, 503}}, h.GetConversation)
	huma.Register(secured, huma.Operation{OperationID: "get-thinking", Method: http.MethodGet, Path: "/api/admin/conversations/{session}/turns/{turn}/thinking", Summary: "一轮里主代理的思考过程，记入审计（管理）", Tags: conversations, Errors: []int{400, 401, 403, 404, 503}}, h.GetThinking)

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
