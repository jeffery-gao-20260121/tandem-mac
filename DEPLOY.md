# 部署

Tandem 是一个镜像：web 和 api 一起构建，api 在 39300 端口同时提供网站、接口和 web 的静态文件。数据库（Postgres）、Langfuse、统一登录（OIDC）都用外部的。

## 本机一键启动

1. 在 `apps/api/.env` 里填好[环境变量](#环境变量)。容器里访问本机上的服务时，地址写 `host.docker.internal`，不要写 `localhost`。
2. 在仓库根目录运行：

   ```powershell
   $env:GOPROXY='https://goproxy.cn,direct'; docker compose -f deploy/compose.yaml up -d --build
   ```

3. 打开 http://localhost:39300 。停止用 `docker compose -f deploy/compose.yaml down`。

## 在 Dokploy 上部署

用 Application（Dockerfile 构建）部署。不用 Compose，因为 `deploy/compose.yaml` 读的 `apps/api/.env` 不在仓库里。

### 1. 建服务

Dokploy → **Projects** → **Create Project**（`tandem`）→ 进入项目 → **Create Service** → **Application**（`tandem`）。

### 2. General

| 位置 | 填什么 |
|---|---|
| Provider | GitHub 或 Git，填 Tandem 仓库地址，Branch 填 `main` |
| Build Type | `Dockerfile` |
| Docker File | `apps/api/Dockerfile` |
| Docker Context Path | `.` |
| Docker Build Stage | 留空 |

### 3. Environment

**Environment Settings** 按 [环境变量](#环境变量) 逐行填 `KEY=VALUE`。

**Build-time Arguments**（可选）：构建服务器在国内时加 `GOPROXY=https://goproxy.cn,direct`；要标版本号时加 `VERSION=<版本号>`。

### 4. Domains

先把域名解析到 Dokploy 服务器，再 **Add Domain**：

| 位置 | 填什么 |
|---|---|
| Host | `tandem.mspbots.ai` |
| Path | `/` |
| Container Port | `39300` |
| HTTPS | 打开，Certificate 选 `Let's Encrypt` |

### 5. 部署

点 **Deploy**。**Deployments** 里看构建日志，**Logs** 里出现 `api started` 即启动成功；打开 `https://tandem.mspbots.ai/healthz` 能访问即可。

## 环境变量

| 变量 | 填什么 |
|---|---|
| `BASE_URL` | 网站地址，如 `https://tandem.mspbots.ai` |
| `DATABASE_URL` | 外部 Postgres 的连接串，如 `postgres://用户:密码@主机:5432/库名?search_path=tandem` |
| `AUTH_SECRET` | 随机串，至少 32 个字符，如 `openssl rand -base64 48` 的输出 |
| `ADMIN_PASSWORD` | 系统管理员密码，至少 12 个字符 |
| `OIDC_ISSUER` | 统一登录的 issuer |
| `OIDC_CLIENT_ID` | 统一登录的 client ID |
| `OIDC_CLIENT_SECRET` | 统一登录的 client secret |
| `LANGFUSE_BASE_URL` | 外部 Langfuse 的地址 |
| `LANGFUSE_PUBLIC_KEY` | Tandem 所用 Langfuse 项目的公钥 |
| `LANGFUSE_SECRET_KEY` | Tandem 所用 Langfuse 项目的私钥 |
| `TZ` | 可选，如 `Asia/Shanghai` |

## 首次部署后

1. **数据库**：表结构在启动时自动迁移。外部库里如果有旧版 Tandem 的 schema，先执行一次 `DROP SCHEMA tandem CASCADE;`（会清空旧数据），再重新部署。
2. **统一登录**：在身份提供方登记回调地址 `<BASE_URL>/api/auth/callback`。
3. **给新应用的系统级 key**：用 `ADMIN_PASSWORD` 登录 `<BASE_URL>/login` → **系统** → **API key** → 新建。
   - 名称：`entry`
   - 权限：`system.organizations.write`、`system.members.write`、`system.members.read`、`system.keys.write`、`system.conversations.read`

   新应用配置 `TANDEM_URL=<BASE_URL>`、`TANDEM_KEY=<这把 key>`。
4. **插件**：默认连 `https://tandem.mspbots.ai`；平台下发时加配置 `TANDEM_LOGIN_URL=https://agent.mspbots.ai/apps/tandem`，到新应用登录绑定。
5. **模型价格**：取自 Langfuse 的模型价格表。缺价格的模型在 Langfuse 的 **Settings → Models** 里加自定义模型，再到 Tandem 的 **系统 → 模型价格** 按新价格重算。

## 更新

推送到 `main` 后在 Dokploy 点 **Deploy**，或者在 General 里打开自动部署。迁移在启动时自动执行。插件和 Tandem 要一起发布：插件改了接口时，同步提高 Tandem 的最低插件版本 `min_plugin_version`。
