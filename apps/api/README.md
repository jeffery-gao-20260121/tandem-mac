# api

Tandem 的接入层和服务层：插件和外部应用的接口、SCIM 接口、到 Langfuse 的转发、网站接口和 web 的静态文件，以及通用的组织与权限系统。用 Go 编写，编译成一个静态二进制，在 Docker 里运行。设计见 [接入层.md](../../docs/layers/接入层.md)、[服务层.md](../../docs/layers/服务层.md) 和 [组织与权限.md](../../docs/layers/组织与权限.md)。

## 接口

全部接口的契约是 `docs/openapi.json`（重新生成见[开发](#开发)）。路径的划分和插件、外部应用、SCIM 的接口见[接入层.md](../../docs/layers/接入层.md)，网站接口见[展示层.md](../../docs/layers/展示层.md#网站接口一览)，业务规则见[服务层.md](../../docs/layers/服务层.md)，组织、权限和归属的规则见[组织与权限.md](../../docs/layers/组织与权限.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 统计库（Postgres 16） | 全部业务数据，在外部实例的 `tandem` schema 里：schema 由运维手动建，账号的默认 `search_path` 设在数据库端，见 [DEPLOY.md](../../DEPLOY.md#要执行的命令)。表结构是 `migrations/` 里的 SQL 迁移，api 启动时用 goose 执行；查询写在 `queries/`，由 sqlc 生成 Go 代码 |
| Langfuse（v4） | 用项目的 API key（public key 加 secret key，Basic 认证）访问：读对话和列出要删除的 trace 用 `GET /api/public/v2/observations`，按删除申请删除 trace 用 `DELETE /api/public/traces`，估算费用的模型价格表用 `GET /api/public/models`；插件的上报转发到 `/api/public/otel/v1/traces` 和 `/api/public/media` |
| 身份提供方 | 可选，一个 OIDC 身份提供方，用环境变量 `OIDC_ISSUER`、`OIDC_CLIENT_ID`、`OIDC_CLIENT_SECRET` 配置；第一次登录时取它的发现文档，之后缓存在进程里。不配时网站只开放系统管理员登录，`GET /api/auth/methods` 只返回 `password` |

主要的库：huma（接到标准库的 ServeMux 上，登记接口并生成契约）、标准库 net/http（反向代理、跨站请求保护）、crypto/hkdf 和 log/slog、cobra、pgx、goose、go-oidc、x/oauth2、gorilla/securecookie、httprate、golang-lru、robfig/cron v3、caarlos0/env、godotenv、elimity-com/scim 和 scim2/filter-parser（SCIM 2.0 服务端：发现接口、请求校验、过滤和 PATCH 路径的解析、错误格式）；查询代码用 sqlc 生成。

## 代码结构

按仓库统一的[服务目录结构](../../AGENTS.md#服务目录结构)：

```
main.go               命令行：serve、openapi、health、keys、tasks
internal/
├── api/              huma 登记的接口（routes.go）和处理函数（按资源分文件，和 operationId 同名）；错误格式；请求 ID、访问日志、请求体上限、gzip 请求体、客户端 IP；会话 cookie、API key 和个人令牌的校验、限流、系统管理员密码和设备授权用户码的防爆破；插件授权（devices.go：表单格式的请求、RFC 6749 的错误；签发授权码的网站接口）；统计事件的逐条字段校验；列表接口（lists.go：按查询结构体给契约补可排序、筛选、分面和搜索字段的说明，`format=csv` 时写 CSV）；SCIM 接口（scim.go：在 elimity-com/scim 上实现 User 和 Group 的资源处理，SCIM 属性和成员、用户组之间的映射，过滤只接受 eq 和 and，attributes 和 excludedAttributes）；/lf/* 转发；web 的静态文件
├── models/           接口的请求、响应和校验规则；列表接口的查询结构体（一处声明可排序、可筛选、分面和搜索的字段）和分页响应
├── services/         应用服务：OIDC 登录、系统管理员登录、会话、进入组织和模拟成员、组织、一次性登录链接；组织与权限（iam.go 里的 can 和 scope；单元、成员的编辑、外部应用写入和 CSV 导入、用户组、项目和规则、重新归属、角色、授权和授出的限制、开关的取值、API key、SCIM 同步的读写规则、组织的审计和系统审计）；插件授权（authorizations.go 是授权码，devices.go 是设备授权和换令牌）、令牌、删除组织的数据、入库、费用、报表和导出、周报分享、删除申请、沉默检测、清理、读取对话、健康检查；列表的分页、筛选、排序、搜索、分面和导出审计（lists.go）
├── domain/           注册表（registry.go 是类型，iam.go 是通用的 iam、system 声明，tandem.go 是 Tandem 的声明）、范围和节点的写法、覆盖和锚点、单元树、开关的类型校验和取值链、标签的筛选和归属规则的校验；登录的尝试和 ID token 的邮箱规则、会话（系统管理员标记）、API key、令牌、设备码和用户码的格式、设备授权的轮询规则、授权码的回环地址和 PKCE 校验、User-Agent 里的版本、事件的时间窗口、报表的周期、上一周期、趋势、分段、移动平均和名单规则、沉默规则、保留期、模型价格的匹配和计价（prices.go）、列表游标的编码和校验（cursors.go）、错误，以及由 clients 实现的接口
├── schemas/          sqlc 从迁移和查询生成的代码
├── repositories/     连接统计库、执行迁移、事务、健康检查、定时任务用的 advisory lock
├── clients/          Langfuse（API key 认证、观测的游标分页、删除 trace、模型价格表的分页、健康检查）和身份提供方（OIDC 发现、授权码加 PKCE 的换取、ID token 的签名和 nonce 校验）
├── tasks/            定时任务的时间表（robfig/cron v3），任务本身在 services
└── app/              读取和校验全部环境变量（config.go），组装各层，启动和优雅退出
migrations/           goose 的 SQL 迁移，编进二进制
queries/              sqlc 的查询
docs/openapi.json     接口契约，由 openapi 命令生成
```

- **鉴权**：网站接口用会话 cookie，也认组织级和用户级 API key（同一个校验，不按 key 限流，key 的权限照常经 can 和 scope 判断），外部应用接口和 SCIM 接口用 API key，插件接口和 `/lf/*` 用插件的个人令牌，插件授权的 `/v1/device`、`/v1/token` 不要认证；鉴权之后的权限一律由组织与权限的 can 和 scope 判断。API key 和个人令牌的校验结果在内存里缓存 60 秒，最后使用的时间和 IP（个人令牌另有 User-Agent 里的插件版本和 Claude Code 版本）每分钟最多写一次；吊销 API key 或令牌、停用成员时同时清掉缓存。
- **会话**：cookie 用 `AUTH_SECRET` 经 HKDF 派生的密钥签名和加密，记着邮箱或系统管理员标记、当前组织、是否只在这个组织里和登录时间；每次请求都重新确认成员和组织仍然启用。系统管理员进入组织时模拟一名在职成员，会话另记被模拟的成员，can 和 scope 按这名成员判断；模拟期间的审计操作人是 `admin`，详情里带着被模拟的成员。
- **契约**：每个接口都在 `api/routes.go` 登记，带 tag 和安全方案：`session`（会话 cookie）、`key`（API key，带所需的权限）、`token`（插件的个人令牌）。外部应用接口的 tag 是 `applications`，插件接口的 tag 是 `plugin`，网站接口按资源分 tag；web 的代码生成排除这两个 tag 和跳转类的接口（health、login、callback、link）。SCIM 接口 `/scim/v2/*` 由 elimity-com/scim 提供，自带 `/ServiceProviderConfig`、`/ResourceTypes`、`/Schemas` 发现接口，不在契约里。`POST /v1/events` 关掉了 huma 的整体校验，由处理函数按契约里的 TurnEvent、SessionEvent 逐条校验，不合法的放进 rejected；请求体除了 events 不能有别的字段，用原始请求体检查。

## 配置

只用环境变量，全部在 `internal/app/config.go` 里声明和校验，其他代码不读环境变量（golangci-lint 的 forbidigo 规则会拦下）。缺少必填项、值为空、格式不对，或三个 `OIDC_*` 只填了一部分时，`serve` 和需要数据库的命令启动失败：先一次列出缺的全部变量，都有值后再一次列出格式不对的全部变量。

- **`.env`**：Go 不会自动读 `.env`，由 `app` 在启动时读取当前目录下的 `.env`（用 godotenv），和进程的环境变量合并，同名的以进程的环境变量为准；没有这个文件就只用进程的环境变量。本地开发把 `.env.example` 复制成 `.env` 再填值；`.env` 不提交，也不进镜像。
- **容器里**：镜像里没有 `.env`。本地的 `deploy/compose.yaml` 用 `env_file` 把 `.env` 传进容器；生产的变量写在 Dokploy 应用的 Environment Settings 里，见[基础设施层.md](../../docs/layers/基础设施层.md#配置和密钥)。

| 变量 | 必填 | 用途 | 来源 |
|---|---|---|---|
| `BASE_URL` | 是 | 网站地址，绝对地址；用来拼登录回调地址 `<BASE_URL>/api/auth/callback`、一次性登录链接和 SCIM 的地址 `<BASE_URL>/scim/v2` | 部署的域名 `https://tandem.mspbots.ai`；本地 `http://localhost:39300` |
| `DATABASE_URL` | 是 | 统计库的连接地址，带 `search_path=tandem`；写法见 [DEPLOY.md](../../DEPLOY.md#连接串) | 数据库的维护方 |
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

## 命令行

| 命令 | 作用 |
|---|---|
| `serve` | 执行迁移，在 39300 端口启动服务，在进程里运行定时任务 |
| `openapi` | 输出接口契约 |
| `health` | 请求本机的 `/healthz`，容器健康检查用 |
| `keys create --name … --permissions <系统权限，逗号分隔> [--expires-in-days N]` | 新建系统级 API key，完整的 key 只输出这一次；权限从 `system.organizations.write`、`system.organizations.delete`、`system.members.write`、`system.members.read`、`system.keys.write`、`system.conversations.read` 里选。没有网站时用它引导，外部应用再用这把 key 注册组织和成员、签发 key |
| `tasks run cleanup`、`tasks run silence`、`tasks run attribution`、`tasks run prices` | 立即执行一次定时任务；别的进程正在执行它时跳过，输出 `skipped`；`prices` 只检查能否从 Langfuse 取到价格表 |

除 `openapi` 和 `health` 外的命令都要读配置、连接统计库，连接时同样执行迁移；在容器里用 `docker exec <容器> /api <命令>`（本地是 `docker compose -f deploy/compose.yaml exec api /api <命令>`），容器的查法见 [DEPLOY.md](../../DEPLOY.md#要执行的命令)。命令行的操作记入审计，操作人是 `system`。

## 定时任务

任务和时间表见[服务层.md](../../docs/layers/服务层.md#定时任务tasks)。`internal/tasks` 用 robfig/cron v3 在 `serve` 的进程里按本地时区触发（见[配置](#配置)），任务本身是 services 的 `Cleanup`、`DetectSilence`、`Reattribute`、`RefreshPrices`，取锁用 repositories 的 `Exclusive`（`pg_try_advisory_lock`）；`RefreshPrices` 不取锁，启动时先执行一次，把价格表放在进程内存里；`tasks run` 命令立即执行一次。

## 开发

```
cp .env.example .env
go run . serve
go run . openapi > docs/openapi.json
go vet ./...
golangci-lint run ./...
sqlc generate
```

- **镜像**：在仓库根目录运行 `docker build -f apps/api/Dockerfile -t tandem-api --build-arg VERSION=<版本> .`，不传 `VERSION` 时版本是 dev。镜像分三步构建：先用 Node 和 `package.json` 里 packageManager 指定的 pnpm 构建 web，再编译 api，最后把 api 和 web 的构建产物（放在 `/web`）装进 distroless 镜像；构建上下文的排除规则在 `Dockerfile.dockerignore`。国内网络加 `--build-arg GOPROXY=https://goproxy.cn,direct --build-arg npm_config_registry=https://registry.npmmirror.com`。
- **改表或查询**：迁移在 `migrations/`，查询在 `queries/`，改完运行 `sqlc generate`。单元路径是 ltree，sqlc 把它映射成 Go 的 string；查询里传路径数组写 `sqlc.arg(paths)::text[]::ltree[]`，读路径时直接选列，不要转成 text，否则 sqlc 认不出可空。迁移和生成代码的规则见 [AGENTS.md](../../AGENTS.md#服务目录结构)。
- **没装 Go 或 sqlc 时**：用官方镜像，`docker run --rm -v "${PWD}:/src" -w /src golang:1.27-alpine go vet ./...`，`docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc generate`。国内网络给 Go 加 `-e GOPROXY=https://goproxy.cn,direct`。
- **用本机的 Postgres**：`.env` 里的 `DATABASE_URL` 不写密码，密码放在 pgpass 文件里（Windows 是 `%APPDATA%\postgresql\pgpass.conf`）。
- **本地登录**：在 `.env` 里设 `ADMIN_PASSWORD`，先用系统管理员密码登录，新建组织，进入它添加成员。要用成员登录时再设 `OIDC_*`，在身份提供方登记回调地址 `<BASE_URL>/api/auth/callback`（`BASE_URL` 是 `http://localhost:39300`，经 web 的开发服务器时是 `http://localhost:5173`），再用成员的邮箱经 OIDC 登录。
- **契约**：`docs/openapi.json` 是接口唯一的契约，改了 `models` 或接口登记后用 `go run . openapi > docs/openapi.json` 重新生成；web 的 `models`、`queries` 再在仓库根目录用 `pnpm generate` 从它生成。

## 部署

本地一键启动和在 Dokploy 上部署、更新的步骤见 [DEPLOY.md](../../DEPLOY.md)，运行方式和对入口、数据库的要求见[基础设施层.md](../../docs/layers/基础设施层.md)。
