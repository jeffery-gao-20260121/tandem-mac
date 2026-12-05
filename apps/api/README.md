# api

Tandem 的接入层和服务层：插件和外部应用的接口、SCIM 接口、到 Langfuse 的转发、网站接口和 web 的静态文件，以及通用的组织与权限系统。用 Go 编写，编译成一个静态二进制，在 Docker 里运行。

- 设计：[接入层.md](../../docs/layers/接入层.md)、[服务层.md](../../docs/layers/服务层.md)、[组织与权限.md](../../docs/layers/组织与权限.md)；网站接口见[展示层.md](../../docs/layers/展示层.md#网站接口一览)。
- 接口契约：`docs/openapi.json`，重新生成见[运行](#运行)。
- 代码结构：见 [AGENTS.md](../../AGENTS.md#api)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 统计库（Postgres 16） | 全部业务数据，在外部实例的 `tandem` schema 里：schema 由运维手动建，账号的默认 `search_path` 设在数据库端，见 [DEPLOY.md](../../DEPLOY.md#准备)。表结构是 `migrations/` 里的 SQL 迁移，api 启动时用 goose 执行；查询写在 `queries/`，由 sqlc 生成 Go 代码 |
| Langfuse（v4） | 用项目的 API key（public key 加 secret key，Basic 认证）访问：读对话和列出要删除的 trace 用 `GET /api/public/v2/observations`，按删除申请删除 trace 用 `DELETE /api/public/traces`，估算费用的模型价格表用 `GET /api/public/models`；插件的上报转发到 `/api/public/otel/v1/traces` 和 `/api/public/media` |
| 身份提供方 | 可选，一个 OIDC 身份提供方，用环境变量 `OIDC_ISSUER`、`OIDC_CLIENT_ID`、`OIDC_CLIENT_SECRET` 配置；第一次登录时取它的发现文档，之后缓存在进程里。不配时网站只开放系统管理员登录，`GET /api/auth/methods` 只返回 `password` |

主要的库：huma（接到标准库的 ServeMux 上，登记接口并生成契约）、标准库 net/http（反向代理、跨站请求保护）、crypto/hkdf 和 log/slog、cobra、pgx、goose、go-oidc、x/oauth2、gorilla/securecookie、httprate、golang-lru、robfig/cron v3、caarlos0/env、godotenv、elimity-com/scim 和 scim2/filter-parser（SCIM 2.0 服务端：发现接口、请求校验、过滤和 PATCH 路径的解析、错误格式）；查询代码用 sqlc 生成。

## 配置

只用环境变量，全部在 `internal/app/config.go` 里声明和校验，其他代码不读环境变量（golangci-lint 的 forbidigo 规则会拦下）。缺少必填项、值为空、格式不对，或三个 `OIDC_*` 只填了一部分时，`serve` 和需要数据库的命令启动失败：先一次列出缺的全部变量，都有值后再一次列出格式不对的全部变量。

- **`.env`**：Go 不会自动读 `.env`，由 `app` 在启动时读取当前目录下的 `.env`（用 godotenv），和进程的环境变量合并，同名的以进程的环境变量为准；没有这个文件就只用进程的环境变量。本地开发把 `.env.example` 复制成 `.env` 再填值；`.env` 不提交，也不进镜像。
- **容器里**：镜像里没有 `.env`。本地的 `deploy/compose.yaml` 用 `env_file` 把 `.env` 传进容器；生产的变量写在 Dokploy 应用的 Environment Settings 里，见[基础设施层.md](../../docs/layers/基础设施层.md#配置和密钥)。

| 变量 | 必填 | 用途 | 来源 |
|---|---|---|---|
| `BASE_URL` | 是 | 网站地址，绝对地址；用来拼登录回调地址 `<BASE_URL>/api/auth/callback`、一次性登录链接和 SCIM 的地址 `<BASE_URL>/scim/v2` | 部署的域名 `https://tandem.mspbots.ai`；本地 `http://localhost:39300` |
| `DATABASE_URL` | 是 | 统计库的连接地址，带 `search_path=tandem`；写法见 [DEPLOY.md](../../DEPLOY.md#在-dokploy-上部署) | 数据库的维护方 |
| `AUTH_SECRET` | 是 | 至少 32 个字符；经 HKDF 派生会话 cookie 的签名和加密密钥。更换后全部会话失效，包括系统管理员的 | 部署时随机生成 |
| `ADMIN_PASSWORD` | 是 | 至少 12 个字符；系统管理员的密码，`POST /api/auth/admin` 用它的 SHA-256 摘要做常量时间比较 | 部署时随机生成，存进密码库 |
| `OIDC_ISSUER` | 否 | OIDC 身份提供方的签发方（issuer），绝对地址；其余地址从它的发现文档取。三个 `OIDC_*` 要么都填、要么都不填；都不填时网站只开放系统管理员登录 | 身份提供方 |
| `OIDC_CLIENT_ID` | 否 | 在身份提供方登记应用得到的 client ID | 身份提供方 |
| `OIDC_CLIENT_SECRET` | 否 | 同一个应用的 client secret | 身份提供方 |
| `LANGFUSE_BASE_URL` | 是 | Langfuse 的地址，绝对地址 | SRE |
| `LANGFUSE_PUBLIC_KEY` | 是 | Langfuse 项目的 public key | SRE |
| `LANGFUSE_SECRET_KEY` | 是 | Langfuse 项目的 secret key | SRE |

服务监听 39300 端口。

定时任务按进程的本地时区触发。时区由 Go 运行时读取的环境变量 `TZ` 决定，不经过 `config.go`，所以写在 `.env` 里的 `TZ` 只在经 compose 的 `env_file` 传进容器时起作用，生产在 Dokploy 的环境变量里设；不设时容器里是 UTC，本地 `go run` 用本机的时区。

## 运行

命令行：

| 命令 | 作用 |
|---|---|
| `serve` | 执行迁移，在 39300 端口启动服务，在进程里运行定时任务 |
| `openapi` | 输出接口契约 |
| `health` | 请求本机的 `/healthz`，容器健康检查用 |
| `keys create --name … --permissions <系统权限，逗号分隔> [--expires-in-days N]` | 新建系统级 API key，完整的 key 只输出这一次；权限从 `system.organizations.write`、`system.organizations.delete`、`system.members.write`、`system.members.read`、`system.keys.write`、`system.conversations.read` 里选。没有网站时用它引导，外部应用再用这把 key 注册组织和成员、签发 key |
| `tasks run cleanup`、`tasks run silence`、`tasks run attribution`、`tasks run prices` | 立即执行一次定时任务；别的进程正在执行它时跳过，输出 `skipped`；`prices` 从 Langfuse 取一次价格表，给还没有费用、模型已经有价格的用量补上费用 |

除 `openapi` 和 `health` 外的命令都要读配置、连接统计库，连接时同样执行迁移；在容器里用 `docker exec <容器> /api <命令>`（本地是 `docker compose -f deploy/compose.yaml exec api /api <命令>`），容器的查法见 [DEPLOY.md](../../DEPLOY.md#首次部署后)。命令行的操作记入审计，操作人是 `system`。

本地开发：

```
cp .env.example .env
go run . serve
go run . openapi > docs/openapi.json
go vet ./...
golangci-lint run ./...
sqlc generate
```

- **镜像**：在仓库根目录运行 `docker build -f apps/api/Dockerfile -t tandem-api --build-arg VERSION=<版本> .`，不传 `VERSION` 时版本是 dev。国内网络加 `--build-arg GOPROXY=https://goproxy.cn,direct --build-arg npm_config_registry=https://registry.npmmirror.com`。
- **改表或查询**：迁移在 `migrations/`，查询在 `queries/`，改完运行 `sqlc generate`；写法见 [AGENTS.md](../../AGENTS.md#api)。
- **没装 Go 或 sqlc 时**：用官方镜像，`docker run --rm -v "${PWD}:/src" -w /src golang:1.27-alpine go vet ./...`，`docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc generate`。国内网络给 Go 加 `-e GOPROXY=https://goproxy.cn,direct`。
- **用本机的 Postgres**：`.env` 里的 `DATABASE_URL` 不写密码，密码放在 pgpass 文件里（Windows 是 `%APPDATA%\postgresql\pgpass.conf`）。
- **本地登录**：在 `.env` 里设 `ADMIN_PASSWORD`，先用系统管理员密码登录，新建组织，进入它添加成员。要用成员登录时再设 `OIDC_*`，在身份提供方登记回调地址 `<BASE_URL>/api/auth/callback`（`BASE_URL` 是 `http://localhost:39300`，经 web 的开发服务器时是 `http://localhost:5173`），再用成员的邮箱经 OIDC 登录。
- **契约**：`docs/openapi.json` 是接口唯一的契约，改了 `models` 或接口登记后用 `go run . openapi > docs/openapi.json` 重新生成；web 的 `models`、`queries` 再在仓库根目录用 `pnpm generate` 从它生成。

## 部署

本地一键启动和在 Dokploy 上部署、更新的步骤见 [DEPLOY.md](../../DEPLOY.md)，运行方式和对入口、数据库的要求见[基础设施层.md](../../docs/layers/基础设施层.md)。
