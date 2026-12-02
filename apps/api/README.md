# api

Tandem 的接入层和服务层：插件接口、到 Langfuse 的转发、网站接口。用 Go 编写，编译成一个静态二进制，在 Docker 里运行。设计见 [接入层.md](../../docs/layers/接入层.md) 和 [服务层.md](../../docs/layers/服务层.md)。

目前实现了和 Langfuse 对接的部分：

| 路径 | 作用 |
|---|---|
| `/lf/*` | 插件上报对话：校验个人令牌，换成 Langfuse 项目的 API key 后转发到 Langfuse |
| `GET /api/admin/conversations` | 某个员工在一段时间里的会话列表 |
| `GET /api/admin/conversations/{session}` | 一个会话每轮的提问、回答和工具调用 |
| `GET /api/admin/conversations/{session}/turns/{turn}/thinking` | 一轮的思考过程 |
| `/api/auth/login`、`/api/auth/callback`、`/api/auth/logout` | Microsoft Entra 登录、回调和退出 |
| `GET /healthz` | 数据库和 Langfuse 的健康检查 |

## 依赖

| 依赖 | 用途 |
|---|---|
| Langfuse（v4） | 用项目的 API key（public key 加 secret key，Basic 认证）访问：读对话用 `GET /api/public/v2/observations`；插件的上报转发到 `/api/public/otel/v1/traces` 和 `/api/public/media` |
| 统计库（Postgres） | 令牌、人员名单、授权、开关、审计等。表结构是 `migrations/` 里的 SQL 迁移，api 启动时用 goose 执行；查询写在 `queries/`，由 sqlc 生成 Go 代码 |
| Microsoft Entra ID | 网站登录：OIDC 授权码流程加 PKCE |

主要的库：huma（接到标准库的 ServeMux 上，登记接口并生成契约）、标准库 net/http（反向代理、跨站请求保护）和 log/slog、cobra、pgx、goose、go-oidc、x/oauth2、gorilla/securecookie、httprate、golang-lru、caarlos0/env；查询代码用 sqlc 生成；测试另用 mockoidc。

## 代码结构

按仓库统一的[服务目录结构](../../AGENTS.md#服务目录结构)：

```
main.go               命令行：serve 启动服务，openapi 输出契约，health 请求本机的 /healthz（容器健康检查用）
internal/
├── api/              huma 登记的接口、处理函数，错误格式，请求 ID、访问日志和 panic 恢复，登录会话，/lf/* 转发
├── models/           接口的请求、响应和校验规则：健康检查、登录、对话、错误
├── services/         应用服务：读取对话和审计、登录、令牌校验（缓存 60 秒）和使用记录、开关、名单和授权、健康检查
├── domain/           人员、令牌、登录过程、Langfuse 的观测，和由 clients 实现的接口
├── schemas/          sqlc 从迁移和查询生成的代码
├── repositories/     连接统计库、执行迁移
├── clients/          Langfuse（API key 认证、观测的游标分页、健康检查）和 Microsoft Entra（OIDC）
└── app/              读环境变量，组装各层，启动和优雅退出
migrations/           goose 的 SQL 迁移，编进二进制
queries/              sqlc 的查询
docs/openapi.json     接口契约，由 openapi 命令生成
```

## 配置

只读环境变量，各项的来源见[基础设施层.md](../../docs/layers/基础设施层.md#配置和密钥api-的-env)：

| 变量 | 用途 |
|---|---|
| `BASE_URL` | 网站地址，用来拼登录回调地址 |
| `DATABASE_URL` | 统计库 |
| `AUTH_SECRET` | 会话 cookie 的签名和加密，至少 32 个字符 |
| `AUTH_MICROSOFT_ENTRA_ID_ID`、`AUTH_MICROSOFT_ENTRA_ID_SECRET`、`AUTH_MICROSOFT_ENTRA_ID_ISSUER` | Entra 应用 |
| `BOOTSTRAP_ADMIN_EMAIL` | 可选；授权表为空时，在 `*` 上授予这个人管理 |
| `LANGFUSE_BASE_URL`、`LANGFUSE_PUBLIC_KEY`、`LANGFUSE_SECRET_KEY` | Langfuse 的地址和项目的 API key |

服务监听 3000 端口。

## 开发

```
go run . serve
go run . openapi > docs/openapi.json
go test ./...
golangci-lint run ./...
sqlc generate
docker build -t tandem-api .
```

- **改表或查询**：迁移在 `migrations/`，查询在 `queries/`，改完运行 `sqlc generate`。迁移和生成代码的规则见 [AGENTS.md](../../AGENTS.md#服务目录结构)。
- **没装 Go 或 sqlc 时**：用官方镜像，`docker run --rm -v "${PWD}:/src" -w /src golang:1.27-alpine go test ./...`，`docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc generate`。国内网络给 Go 加 `-e GOPROXY=https://goproxy.cn,direct`；构建镜像时加 `--build-arg GOPROXY=https://goproxy.cn,direct`。
- **数据库集成测试**：services 里令牌、开关、名单、授权和审计的测试要一个空的测试库，用 `TANDEM_TEST_DATABASE_URL` 指定，没有设置就跳过；测试先执行迁移，每个测试都在事务里跑，结束时回滚。
  - 用本机的 Postgres：新建 `tandem_test` 库，地址写 `postgres://postgres@localhost:5432/tandem_test`。
  - 密码不写进地址，放在 pgpass 文件里（Windows 是 `%APPDATA%\postgresql\pgpass.conf`）；在容器里跑测试时，把它挂载成 `/root/.pgpass`，地址里的主机写 `host.docker.internal`。
- **契约**：`docs/openapi.json` 是接口唯一的契约，改了 `models` 或接口登记后用 `go run . openapi > docs/openapi.json` 重新生成；web 的 `models`、`queries` 再在仓库根目录用 `pnpm generate` 从它生成。
