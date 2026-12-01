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
| 统计库（Postgres） | 令牌、人员名单、授权、开关、审计等。表结构是 `internal/database/migrations` 里的 SQL 迁移，api 启动时用 goose 执行；查询写在 `internal/database/queries`，由 sqlc 生成 Go 代码 |
| Microsoft Entra ID | 网站登录：OIDC 授权码流程加 PKCE |

主要的库：标准库 net/http（路由、反向代理、跨站请求保护）和 log/slog、pgx、goose、go-oidc、x/oauth2、gorilla/securecookie、httprate、golang-lru、caarlos0/env；查询代码用 sqlc 生成；测试另用 mockoidc。

## 代码结构

按 Go 社区通行的结构：`cmd/` 放可执行程序，`internal/` 放不对外暴露的包；一个包一种功能，接口由使用方定义。

```
cmd/api/              入口：读配置，组装依赖和路由，收到信号后优雅退出
internal/
├── config/           环境变量
├── server/           中间件（请求 ID、访问日志、panic 恢复），JSON 和错误格式
├── database/         统计库：migrations/ 是 goose 的 SQL 迁移，queries/ 是查询，其余是 sqlc 生成的代码；
│                     Migrate 在启动时执行迁移；databasetest/ 给集成测试执行迁移、开事务
├── langfuse/         Langfuse 客户端：API key 认证、观测数据的游标分页、健康检查
├── gateway/          /lf/* 转发：令牌、路径白名单、内容开关、限流、换认证头
├── tokens/           个人令牌的校验（缓存 60 秒）和使用记录
├── policies/         开关，取最长的匹配前缀
├── namespaces/       人员名单、授权判断、第一个管理员
├── audit/            审计记录
├── auth/             Entra 登录和会话
├── conversations/    读取对话：会话列表、每轮的内容、思考过程
└── health/           健康检查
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
go run ./cmd/api
go test ./...
golangci-lint run ./...
sqlc generate
docker build -t tandem-api .
```

- **改表或查询**：表结构只在 `internal/database/migrations` 里改，新加一个编号更大的迁移文件，不改已有的；查询改在 `internal/database/queries`；然后运行 `sqlc generate`，生成的代码一起提交。CI 用 `sqlc diff` 检查生成的代码是否最新。
- **没装 Go 或 sqlc 时**：用官方镜像，`docker run --rm -v "${PWD}:/src" -w /src golang:1.27-alpine go test ./...`，`docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc generate`。国内网络给 Go 加 `-e GOPROXY=https://goproxy.cn,direct`；构建镜像时加 `--build-arg GOPROXY=https://goproxy.cn,direct`。
- **数据库集成测试**：tokens、policies、namespaces、audit 的测试要一个空的测试库，用 `TANDEM_TEST_DATABASE_URL` 指定，没有设置就跳过；测试先执行迁移，每个测试都在事务里跑，结束时回滚。
  - 用本机的 Postgres：新建 `tandem_test` 库，地址写 `postgres://postgres@localhost:5432/tandem_test`。
  - 密码不写进地址，放在 pgpass 文件里（Windows 是 `%APPDATA%\postgresql\pgpass.conf`）；在容器里跑测试时，把它挂载成 `/root/.pgpass`，地址里的主机写 `host.docker.internal`。
- **契约**：网站接口的入参和出参以 `packages/models` 的 `api` 为准，JSON 字段和类型要和那里的 zod schema 一致。
