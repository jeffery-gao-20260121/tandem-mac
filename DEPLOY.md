# 部署

Tandem 只有一个镜像：api 带着 web，容器里监听 39300 端口。Postgres、Langfuse 和 OIDC 身份提供方都用外部的，OIDC 可选。上层应用 `https://agent.mspbots.ai/apps/tandem` 由平台的 App Publish 发布，本文只写到给它建系统级 key。

Dokploy 的界面名称和行为按 [Dokploy 官方文档](https://docs.dokploy.com/docs/core)和 Dokploy 源码核对，GitHub 的按 GitHub 官方文档，均为 2026-12-04 查阅，当时 Dokploy 最新版是 v0.31.8。

## 本机一键启动

1. 把 `apps/api/.env.example` 复制成 `apps/api/.env`，按[环境变量](#环境变量)填写：`BASE_URL` 填 `http://localhost:39300`；连本机上的服务（如本机的 Postgres）时主机写 `host.docker.internal`，不写 `localhost`。
2. 在仓库根目录执行[命令 6](#要执行的命令)，打开 http://localhost:39300 。

## 在 Dokploy 上部署

用 Application 的 Dockerfile 构建，不用 Compose：Dokploy 的 Compose 把变量写进 compose 文件旁边的 `.env`，而 `deploy/compose.yaml` 读的是 `apps/api/.env`。

### 准备

| 在哪 | 做什么 |
|---|---|
| 本机 | 生成 `AUTH_SECRET` 和 `ADMIN_PASSWORD`：[命令 1](#要执行的命令) |
| 数据库 | 建 `tandem` schema、给账号设默认的 `search_path` 并验证，有旧的先删：[命令 2](#要执行的命令)。api 不建 schema，只在启动时迁移表 |
| DNS 服务商 | `tandem.mspbots.ai` 的 A 记录指向 Dokploy 所在服务器的公网 IP，Traefik 在这台上；要经过公司统一的前端代理时指向前端代理，再按[前端代理](#前端代理)配转发 |
| Dokploy 集群 | 镜像在 Dokploy 所在的节点上构建，这个节点要能访问 GitHub、Docker Hub 和 gcr.io（基础镜像）、npm 源和 Go 模块代理，Dokploy 建议它至少 4 GB 内存、2 核；可能运行 api 的节点都要能访问外部的 Postgres 和 Langfuse；80、443 对公网开放。集群有多个节点时，还要按[多节点集群](#多节点集群)配镜像仓库或限定节点 |

### 1. 建应用

Dokploy 左栏 **Projects** → **Create Project**：Name 填 `tandem`，Description 留空 → **Create**。

进入项目 → **Create Service** → **Application**，填完点 **Create**：

| 字段 | 填什么 |
|---|---|
| Name | `tandem` |
| Select a Server | 有这一项时保持默认 `Dokploy`，即部署到 Dokploy 所在的服务器 |
| App Name | 保持自动生成的值。它是 Swarm 服务名，显示在应用页面的标题下面，[命令 4](#要执行的命令)要用 |
| Description | 留空 |

### 2. General

**Provider**：选 **Git** 页签，填完点 **Save**。

| 字段 | 填什么 |
|---|---|
| Repository URL | `https://github.com/opendesign-os/tandem.git`，公开仓库不用认证 |
| Add SSH Key | 不用，私有仓库才要，见[改成私有仓库时](#改成私有仓库时) |
| Branch | `main` |
| Build Path | `/`，即仓库根目录：构建要用整个仓库 |
| Watch Paths | 逐条 **Add**：`apps/**`、`packages/**`、`package.json`、`pnpm-lock.yaml`、`pnpm-workspace.yaml`、`tsconfig.base.json`，即构建用到的文件，只有它们变了才自动部署；留空则任何改动都部署。写法是 glob（Dokploy 用 micromatch 匹配），只对[推送后自动部署](#推送后自动部署)起作用 |
| Enable Submodules | 关 |

**Build Type**：选 **Dockerfile**，填完点 **Save**。

| 字段 | 填什么 |
|---|---|
| Docker File | `apps/api/Dockerfile`，相对 Build Path |
| Docker Context Path | `.`，即仓库根目录。不能留空：留空会用 Dockerfile 所在的 `apps/api`，构建失败 |
| Docker Build Stage | 留空，构建最后一个阶段，即运行用的镜像 |

【需实测】官方文档没写 Dokploy 用哪种构建器。按源码，它在服务器上执行 `docker build`（Docker 28，默认 BuildKit），Dockerfile 里的 `RUN --mount=type=cache` 和 `apps/api/Dockerfile.dockerignore` 都要 BuildKit，应当生效。首次构建的日志以 `#0 building with "default" instance using docker driver`、`#1 [internal] load build definition from Dockerfile` 这样的行开头就是 BuildKit；如果是 `Step 1/…` 或报 `the --mount option requires BuildKit`，改在本机或 CI 用 `docker build -f apps/api/Dockerfile .` 构建镜像、推到镜像仓库，Provider 改用 **Docker** 页签部署这个镜像。

**Deploy Settings**（General 页签顶部）：

| 字段 | 填什么 |
|---|---|
| Autodeploy | 开，推送后自动部署要用 |
| Clean Cache | 关；开了每次构建都不用缓存，很慢 |
| Deploy | 其余页签都配好后点，见下面的“部署和检查” |
| Reload、Rebuild、Start、Stop | 不用 |
| Open Terminal | 用不了：镜像里没有 shell。要在容器里执行命令见[命令 4](#要执行的命令) |

### 3. Environment

填完点 **Save**。

| 字段 | 填什么 |
|---|---|
| Environment Settings | [环境变量](#环境变量)，每行一个 `KEY=VALUE` |
| Build-time Arguments | 一般留空。服务器在国内时加两行 `GOPROXY=https://goproxy.cn,direct` 和 `npm_config_registry=https://registry.npmmirror.com`；要标版本号时加 `VERSION=<版本号>`，不加时 `/healthz` 里的版本是 `dev` |
| Build-time Secrets | 留空 |
| Create Environment File | 关：镜像用不到 `.env`，变量在运行时注入容器 |

### 4. Domains

DNS 生效后点 **Add Domain**，填完点 **Create**：

| 字段 | 填什么 |
|---|---|
| Host | `tandem.mspbots.ai` |
| Path | `/` |
| Internal Path | 留空，默认 `/` |
| Strip Path | 关 |
| Container Port | `39300` |
| Custom Entrypoint | 关 |
| HTTPS | 开；经过前端代理、由它负责 TLS 时关，见[前端代理](#前端代理) |
| Certificate Provider | `Let's Encrypt`；HTTPS 关时没有这一项 |
| Middlewares | 留空 |

### 前端代理

`tandem.mspbots.ai` 解析到公司统一的前端代理（OpenResty，`192.34.22.55`，响应头带 `Server: openresty`）时，请求先到前端代理，再由它转给 Dokploy 主节点上的 Traefik。前端代理没配转发时返回 502。两种接法选一种，和运维约定：

| 接法 | 前端代理 | Dokploy 的 Domains |
|---|---|---|
| 一：前端代理负责 TLS | 用公司的证书终止 HTTPS，解密后按 HTTP 转给 Dokploy 主节点的 80，配置见下 | HTTPS 关。开着时 Traefik 会把转来的 HTTP 重定向到 HTTPS，形成循环 |
| 二：按 TCP 透传 | 443 按 SNI 原样透传到 Dokploy 主节点的 443；80 也转给它，Let's Encrypt 要经 80 验证 | 保持 HTTPS 开、Let's Encrypt |

接法一，运维在前端代理上加的 OpenResty/Nginx 配置：

```nginx
server {
    listen 80;
    server_name tandem.mspbots.ai;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    server_name tandem.mspbots.ai;
    ssl_certificate     <证书文件>;
    ssl_certificate_key <私钥文件>;
    client_max_body_size 16m;

    location / {
        proxy_pass http://<Dokploy 主节点内网 IP>:80;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_read_timeout 120s;
    }
}
```

| 配置 | 为什么 |
|---|---|
| `proxy_set_header Host $host` | 必须保留：Traefik 按 Host 把请求路由到 Tandem，丢了就返回 `404 page not found` |
| `X-Forwarded-Proto`、`X-Forwarded-For` | 告诉后面原来的协议和客户端的 IP |
| `proxy_http_version 1.1` | 用 HTTP/1.1 连 Traefik，Nginx 默认用 1.0 |
| `client_max_body_size 16m` | Nginx 默认只收 1 MB 的请求体，插件上传对话一次最多 10 MB，小了报 413 |
| `proxy_read_timeout 120s` | api 调 Langfuse 最长等 60 秒，和 Nginx 默认的 60 秒一样，留出余量 |
| `http2` | 页面冷加载要并行下载一百多个分包文件，对浏览器要开 HTTP/2 |

Dokploy 主节点的 80 只对前端代理开放。哪一层出问题，按[命令 3](#要执行的命令)分层排查。

【需实测】api 取 `X-Forwarded-For` 的最后一项作为客户端的 IP，多了前端代理这一跳后可能都成了前端代理的 IP：按 IP 的限流（如系统管理员登录）、审计和令牌里记的 IP 都会受影响。部署后对照 Logs 里记的 IP 确认。

### 5. Advanced

| 字段 | 填什么 |
|---|---|
| Run Command | 留空：镜像自带启动命令 `/api serve`，填了会替换它 |
| Cluster Settings → Replicas | `1` |
| Cluster Settings → Select a registry | 单节点选 None；多节点见[多节点集群](#多节点集群) |
| Cluster Settings → Swarm Settings → Health Check | 建议填，见下表 |
| Cluster Settings → Swarm Settings → Placement | 单节点不填；多节点见[多节点集群](#多节点集群) |
| Swarm Settings 的其余项、Resources、Volumes、Redirects、Security、Ports、Traefik、Build Server | 保持默认：服务不存文件，外部访问走 Domains，不用开端口 |

Cluster Settings 改完点 **Save**，再到 General 点 **Deploy** 才生效。

**Health Check**，填完点 **Save Health Check**：

| 字段 | 填什么 |
|---|---|
| Test Commands | 点 **Add Command** 加三项，依次填 `CMD`、`/api`、`health` |
| Interval (nanoseconds) | `30000000000`，即 30 秒 |
| Timeout (nanoseconds) | `10000000000` |
| Start Period (nanoseconds) | `30000000000` |
| Retries | `3` |

镜像里没有 curl，用 api 自带的 `health` 命令请求本机的 `/healthz`。配了以后，部署时新容器健康才替换旧容器，失败自动回滚；数据库或 Langfuse 连不上时容器也会被判为不健康并重启。【需实测】上表是 v0.31.8 源码里的表单；官方文档的示例是往 Health Check 里粘贴 JSON，遇到这种输入框时填 `{"Test": ["CMD", "/api", "health"], "Interval": 30000000000, "Timeout": 10000000000, "StartPeriod": 30000000000, "Retries": 3}`。

其余页签（Preview Deployments、Schedules、Volume Backups、Patches、Monitoring）不用动。

### 多节点集群

Dokploy 在它所在的节点上构建镜像，镜像只存在这个节点本地。集群有多个节点时，Swarm 可能把容器排到别的节点，那里拉不到镜像，部署报 `pull access denied for tandem-xxxx, repository does not exist or may require 'docker login'`。两种做法选一种，改完都要在 General 点 **Deploy**。

**做法一：配镜像仓库**，容器能跑在任何节点上（官方文档的集群一节要求这样做）：

| 在哪 | 填什么 |
|---|---|
| Dokploy → Settings → Registry → **Add Registry** | Registry Name：随意；Username、Password：镜像仓库的账号，要能推送；Image Prefix：仓库里的命名空间，不填时用 Username；Registry URL：仓库的主机名，如 `ghcr.io`；Server：留空 → **Test Registry** → **Create** |
| 应用 → Advanced → Cluster Settings → Select a registry | 选上面的仓库 → **Save** |

构建后 Dokploy 把镜像推成 `<Registry URL>/<Image Prefix>/<App Name>`，创建服务时带上仓库的凭据，其他节点从仓库拉取。【需实测】Registry URL 带不带 `https://`、用 Docker Hub 时怎么填，文档和源码对不上，以 Test Registry 通过为准。

**做法二：限定在构建镜像的节点上运行**，不用镜像仓库，但 api 只能跑在这个节点上：

| 在哪 | 填什么 |
|---|---|
| Dokploy 所在的服务器 | 执行 `docker node ls`，ID 后面带 `*` 的一行是本机，记下它的 HOSTNAME |
| 应用 → Advanced → Cluster Settings → Swarm Settings → Placement | Constraints：点 **Add Constraint**，填 `node.hostname==<上面的 HOSTNAME>`；集群只有一个管理节点时也可以填 `node.role==manager` → **Save Placement** |

【需实测】上表是 v0.31.8 源码里的表单；遇到 JSON 输入框时填 `{"Constraints": ["node.hostname==<HOSTNAME>"]}`。

### 6. 部署和检查

| 在哪 | 做什么 |
|---|---|
| General → **Deploy** | 点击并确认 |
| Deployments | 最新一条点 **View** 看构建日志；第一次要下载全部依赖，较慢 |
| Logs | 出现 `"msg":"api started"` 即启动成功。启动失败时容器反复重启：变量缺失或格式不对时这里列出这些变量；迁移报错和部署报错见[常见报错](#常见报错) |
| 本机 | [命令 3](#要执行的命令)检查健康，访问不通时按它分层排查 |

### 推送后自动部署

两种方式选一种。

**方式一：Git 加 GitHub Webhook**，Provider 保持上面的 Git：

| 在哪 | 填什么 |
|---|---|
| 应用 → General → Autodeploy | 开 |
| 应用 → Deployments | 复制页面上的 **Webhook URL**，形如 `<Dokploy 面板地址>/api/deploy/<token>`。它用的是你打开面板时的地址，GitHub 要能访问到 |
| GitHub → `opendesign-os/tandem` → Settings → Webhooks → **Add webhook**（要仓库的 admin 权限） | Payload URL：上面的 Webhook URL；Content type：`application/json`；Secret：留空；SSL verification：保持默认；Which events would you like to trigger this webhook?：Just the push event；Active：勾选 → **Add webhook** |

【需实测】Dokploy 文档没写 GitHub 这一侧怎么填，上表按 Dokploy 源码：它从 push 事件的 JSON 里取 `ref` 和 `commits`，分支要等于 Branch，改动要命中 Watch Paths。加好后 GitHub 的 Recent Deliveries 里 ping 返回 200 即连通。

**方式二：GitHub App**，Provider 改用 Github：

| 在哪 | 填什么 |
|---|---|
| Dokploy → Settings → Git → **Github** | Organization? 开，Organization name 填 `opendesign-os`（仓库属于组织，要组织 owner 操作）→ **Create GitHub App**，到 GitHub 上确认创建 |
| Dokploy → Settings → Git | 新 App 旁点 **Install** → Only select repositories 选 `tandem` → **Install & Authorize** |
| 应用 → General → Provider → **Github** | Github Account：上面的 App；Repository：`tandem`；Branch：`main`；Build Path：`/`；Trigger Type：On Push；Watch Paths：同上；Enable Submodules：关 → **Save** |
| 应用 → General → Autodeploy | 开 |

GitHub App 的 Webhook 同样指向打开面板时的地址，GitHub 要能访问到。

### 改成私有仓库时

| 在哪 | 做什么 |
|---|---|
| Dokploy → Settings → SSH Keys → **Create SSH Key** | 生成 Ed25519 的 key，复制公钥 |
| GitHub → 仓库 → Settings → Deploy keys → **Add deploy key** | Title 随意，Key 粘贴公钥，不勾 Allow write access（只读）→ **Add key** |
| 应用 → General → Provider → Git | Repository URL 改成 `git@github.com:opendesign-os/tandem.git`，SSH Key 选这把 key → **Save** |

用 GitHub App 的不用改，安装时已经选了这个仓库。

## 环境变量

Dokploy 写在 Environment Settings，本机写在 `apps/api/.env`。缺必填项或格式不对时 api 不启动：日志里先列出缺的全部变量，都有值后再列出格式不对的。

| 变量 | 必填 | 填什么 |
|---|---|---|
| `BASE_URL` | 是 | 网站地址，绝对地址：`https://tandem.mspbots.ai`；本机 `http://localhost:39300` |
| `DATABASE_URL` | 是 | 外部 Postgres 16 的连接串，写法见下面的[连接串](#连接串) |
| `AUTH_SECRET` | 是 | 至少 32 个字符，用[命令 1](#要执行的命令)生成；更换后全部会话失效 |
| `ADMIN_PASSWORD` | 是 | 系统管理员密码，至少 12 个字符，用[命令 1](#要执行的命令)生成，存进密码库 |
| `LANGFUSE_BASE_URL` | 是 | 外部 Langfuse 的地址，绝对地址 |
| `LANGFUSE_PUBLIC_KEY` | 是 | Tandem 所用 Langfuse 项目的 public key |
| `LANGFUSE_SECRET_KEY` | 是 | 同一个项目的 secret key |
| `OIDC_ISSUER` | 否 | OIDC 身份提供方的 issuer，绝对地址 |
| `OIDC_CLIENT_ID` | 否 | 在身份提供方登记应用得到的 client ID |
| `OIDC_CLIENT_SECRET` | 否 | 同一个应用的 client secret |
| `TZ` | 否 | 定时任务的时区，如 `Asia/Shanghai`；不填是 UTC |

三个 `OIDC_*` 要么都填，要么都不填，只填一部分时启动失败。Tandem 目前只从上层应用进入，所以都不填：网站只有系统管理员能登录，成员从上层应用进入。要让成员直接登录网站时，见[首次部署后](#首次部署后)的“OIDC 登录”。

### 连接串

```
postgres://<用户名>:<密码>@<主机>:<端口>/<库名>?search_path=tandem
```

| 项 | 要求 |
|---|---|
| `search_path=tandem` | 带上，作为第二重保证；主要靠[命令 2](#要执行的命令) ② 在数据库端给账号设默认的 `search_path`。两处都没生效时迁移往 public 里建表，PostgreSQL 15 起普通账号不能在 public 里建表，见[常见报错](#常见报错) |
| 用户名、密码 | 账号是 `tandem` schema 的所有者，或者对它有 USAGE 和 CREATE 权限。里面的特殊字符要做 URL 编码：`@` 写成 `%40`，`:` 写成 `%3A`，`/` 写成 `%2F`，`#` 写成 `%23`，`?` 写成 `%3F`，`%` 写成 `%25` |
| SSL | 需要时在后面接 `&sslmode=require` |
| 主机 | 可能运行 api 的每个 Dokploy 节点都要能访问到；用内网地址时确认这些节点和数据库网络相通 |
| 连接池 | 最好直接连 Postgres；前面有 PgBouncer 时要用会话模式，见命令 2 |

## 首次部署后

### 系统级 key

给上层应用建一把系统级 key：

| 在哪 | 做什么 |
|---|---|
| `https://tandem.mspbots.ai/login` → 系统管理员 | 系统管理员密码填 `ADMIN_PASSWORD` → **以系统管理员登录** |
| 系统 → API key → **新建 API key** | 名称：`entry`；有效期（天）：留空即不过期；权限勾选 `system.organizations.write`、`system.members.write`、`system.members.read`、`system.keys.write`、`system.conversations.read` → **创建** |
| “复制你的 API key”对话框 | 复制 key（只显示这一次），连同地址 `https://tandem.mspbots.ai` 交给平台 |

也可以在 Dokploy 服务器上用[命令 4](#要执行的命令)建。

### 插件

平台下发插件时的配置：

| 配置 | 值 |
|---|---|
| `TANDEM_URL` | `https://tandem.mspbots.ai`，插件默认就是这个，可以不配 |
| `TANDEM_LOGIN_URL` | `https://agent.mspbots.ai/apps/tandem`，必须配：员工在上层应用登录后绑定插件 |

### 模型价格

费用按 Langfuse 的模型价格表估算。Tandem 的 系统 → 模型价格 页面列出没有价格的模型：

| 在哪 | 做什么 |
|---|---|
| Langfuse → Tandem 所用的项目 → Settings → Models | 新增模型：match pattern 匹配页面上列出的模型 ID，填上各项价格 |
| Tandem → 系统 → 模型价格 → **按新价格重算** | Tandem 每 10 分钟同步一次价格表；同步后选开始和结束日期（UTC），点 **按新价格重算** |

### OIDC 登录（可选）

只有要让成员直接登录 Tandem 网站时才配：

| 在哪 | 填什么 |
|---|---|
| 身份提供方 | 登记 Web 应用（机密客户端，授权码加 PKCE）；回调地址 `https://tandem.mspbots.ai/api/auth/callback`；权限 openid、email、profile；ID token 要带 email，`email_verified` 不能是 false |
| Dokploy → 应用 → Environment | 加上 `OIDC_ISSUER`、`OIDC_CLIENT_ID`、`OIDC_CLIENT_SECRET` → **Save** → General → **Deploy** |

## 更新

| 场景 | 做什么 |
|---|---|
| 代码合并到 `main` | 配了[推送后自动部署](#推送后自动部署)时自动构建和部署，改动要命中 Watch Paths；否则在 General 点 **Deploy** |
| 改了 Environment | **Save** 后点 **Deploy** |
| 表结构变了 | 不用操作，api 启动时自动迁移 |
| 插件改了登录或上报的约定 | 插件和 Tandem 同一次发布，并把 `apps/api/internal/domain/tandem.go` 里 `min_plugin_version` 的默认值调到新的插件版本 |

## 常见报错

| 现象 | 在哪看到 | 原因 | 处理 |
|---|---|---|---|
| `create version table "goose_db_version": permission denied for schema public` | Logs | `search_path` 没生效，迁移往 public 里建表；PostgreSQL 15 起普通账号不能在 public 里建表。没生效是因为连接串漏了 `search_path=tandem`，或者数据库前面的连接池丢掉了它 | 照[命令 2](#要执行的命令) ② 在数据库端给账号设默认 `search_path`，再照 ④ 验证 |
| `unsupported startup parameter: search_path`（或 `plan_cache_mode`） | Logs | 数据库前面的 PgBouncer 不接受这个启动参数 | 直接连 Postgres；要经过 PgBouncer 时请它的管理员把参数加进 `ignore_startup_parameters`，再照命令 2 ② 在数据库端设 |
| `no schema has been selected to create in` | Logs | `tandem` schema 不存在，或者账号对它没有 USAGE 权限 | 照命令 2 ① 建 schema 或授权 |
| `permission denied for schema tandem` | Logs | 账号对 `tandem` 没有 CREATE 权限 | `GRANT USAGE, CREATE ON SCHEMA tandem TO <用户名>;` |
| `permission denied to create extension "ltree"` | Logs | 账号对库没有 CREATE 权限 | 照命令 2 ③ 由管理员先建 |
| `type "ltree" does not exist` | Logs | 这个库的 ltree 已经装在别的 schema 里（一个库只能装一份），不在 `search_path` 上 | 把它所在的 schema 加进 `search_path`，如命令 2 ② 里改成 `search_path = tandem, public`，连接串改成 `?search_path=tandem,public` |
| `prepared statement ... already exists` | Logs | 数据库前面是事务模式的 PgBouncer | 改用会话模式，或者直接连 Postgres，见命令 2 |
| `pull access denied for tandem-xxxx, repository does not exist or may require 'docker login'` | Deployments | 多节点时容器排到了没有镜像的节点 | 配镜像仓库或限定节点，见[多节点集群](#多节点集群) |
| 502，响应头 `Server: openresty` | 浏览器或 `curl` | 公司的前端代理没把这个域名转给 Dokploy，或者转过去了但后面没起来 | 照[命令 3](#要执行的命令)在 Dokploy 主节点上测：通了就是前端代理的转发没配好，按[前端代理](#前端代理)配；不通就看 Deployments 和 Logs |
| 413 Request Entity Too Large | 插件日志、浏览器 | 前端代理的请求体上限太小，Nginx 默认 1 MB | 前端代理设 `client_max_body_size 16m` |
| 重定向次数过多 | 浏览器 | 前端代理按 HTTP 转给 Dokploy，Dokploy 的域名又开着 HTTPS，Traefik 把 HTTP 重定向到 HTTPS | 接法一要关掉 Domains 里的 HTTPS |
| `404 page not found`（Traefik 的） | 浏览器或 `curl` | Traefik 没有这个域名的路由：Domains 没配好，或者前端代理没带原来的 Host | 检查 Domains 的 Host；前端代理加上 `proxy_set_header Host $host` |

## 要执行的命令

按执行顺序。

**1. 生成随机串**（本机）：`AUTH_SECRET`、`ADMIN_PASSWORD` 各执行一次，每次输出 64 个字符。

```bash
openssl rand -base64 48
```

Windows PowerShell 没有 openssl 时：

```powershell
$b = New-Object byte[] 48; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); [Convert]::ToBase64String($b)
```

**2. 准备数据库**（数据库，首次部署前执行一次）：api 不建 schema，只在启动时往 `search_path` 指的 schema 里迁移表。下面的连接串和 `DATABASE_URL` 一样，只是去掉 `?search_path=tandem`，psql 不认这个参数；要 SSL 时改接 `?sslmode=require`。没装 psql 时，在能连上数据库的 Dokploy 节点上把 `psql` 换成 `docker run --rm postgres:16 psql`。

① 建 schema。用 `DATABASE_URL` 里的账号建，账号就是 schema 的所有者：

```bash
psql "postgres://<用户名>:<密码>@<主机>:<端口>/<库名>" -c "CREATE SCHEMA tandem;"
```

账号不能建 schema、由管理员建时，管理员再给它授权：

```bash
psql "postgres://<管理员>:<密码>@<主机>:<端口>/<库名>" -c "CREATE SCHEMA tandem;" -c "GRANT USAGE, CREATE ON SCHEMA tandem TO <用户名>;"
```

② 给账号设默认的 `search_path`。这一步是主要的保证：设在数据库端，不依赖连接串，数据库前面的连接池（PgBouncer 或代理）丢掉连接时带的参数也不受影响；连接串里的 `?search_path=tandem` 照样保留，作为第二重保证。api 连接时用同样的方式带的 `plan_cache_mode`（让报表查询按实际参数规划）也一起设上。由管理员或账号本人执行：

```bash
psql "postgres://<用户名>:<密码>@<主机>:<端口>/<库名>" -c "ALTER ROLE <用户名> IN DATABASE <库名> SET search_path = tandem;" -c "ALTER ROLE <用户名> IN DATABASE <库名> SET plan_cache_mode = force_custom_plan;"
```

③ 建 `ltree` 扩展。账号对库有 CREATE 权限时由迁移自己建，跳过这一步；没有时由管理员先建在 `tandem` 里：

```bash
psql "postgres://<管理员>:<密码>@<主机>:<端口>/<库名>" -c "CREATE EXTENSION IF NOT EXISTS ltree SCHEMA tandem;"
```

④ 验证。用 Tandem 的账号、走和 `DATABASE_URL` 相同的主机和端口重新连接：`search_path` 应为 `tandem`，`has_schema_privilege` 应为 `t`：

```bash
psql "postgres://<用户名>:<密码>@<主机>:<端口>/<库名>" -c "SHOW search_path;" -c "SELECT has_schema_privilege('tandem', 'CREATE');"
```

查 schema 的所有者，没有输出就是 schema 不存在：

```bash
psql "postgres://<用户名>:<密码>@<主机>:<端口>/<库名>" -c "SELECT nspowner::regrole FROM pg_namespace WHERE nspname = 'tandem';"
```

改了账号的默认设置以后，只有新建的数据库会话才生效：重新部署 api；经过 PgBouncer 时，它池里的旧连接要等回收（`server_lifetime`，默认 3600 秒）或者重启连接池。

⑤ 有旧版 Tandem 留下的 schema 就删掉重建，旧数据会清空（基线迁移重置过，旧的不能直接升级）。由 schema 的所有者执行；所有者是管理员时，重建后照 ① 再授一次权。②的账号设置不受影响：

```bash
psql "postgres://<用户名>:<密码>@<主机>:<端口>/<库名>" -c "DROP SCHEMA tandem CASCADE;" -c "CREATE SCHEMA tandem;"
```

数据库前面是 PgBouncer 时用会话模式（`pool_mode = session`），或者直接连 Postgres，不要用事务模式：事务模式下 PgBouncer 不支持会话级的 advisory lock，迁移的会话锁和定时任务的锁都会失效；PgBouncer 低于 1.21.0，或者 `max_prepared_statements` 设成 0 时，pgx 默认用的预编译语句会报 `prepared statement ... already exists` 一类的错误（PgBouncer 1.26.1 和 pgx v5.13.0 的文档，2026-12-04 查阅）。

迁移报错的原因和处理见[常见报错](#常见报错)。

**3. 检查健康**（本机，部署后；分层排查时另在 Dokploy 主节点上）：返回 200 且 `status`、`db`、`langfuse` 都是 `ok` 即正常；返回 503 时 `status` 是 `degraded`，看哪一项是 `error`。Windows PowerShell 里写 `curl.exe`。

```bash
curl https://tandem.mspbots.ai/healthz
```

看网站开放的登录方式：没配 OIDC 时 `methods` 只有 `password`（系统管理员），配了会多出 `oidc`。

```bash
curl https://tandem.mspbots.ai/api/auth/methods
```

访问不通时分层排查。先在 Dokploy 主节点上绕过前端代理，直接测 Traefik 和 Tandem：

```bash
curl -si -H "Host: tandem.mspbots.ai" http://127.0.0.1/healthz
```

| 结果 | 说明 |
|---|---|
| 200 和健康检查的 JSON | Traefik 和 Tandem 都正常，问题在前面：DNS 或前端代理 |
| 301 或 308，跳到 `https://` | 这个域名在 Dokploy 开着 HTTPS。直接解析到 Dokploy 或用接法二时正常，改测 HTTPS：`curl -sik --resolve tandem.mspbots.ai:443:127.0.0.1 https://tandem.mspbots.ai/healthz`；用接法一时要关掉 HTTPS |
| `404 page not found` | Traefik 没有这个域名的路由：检查 Domains 的 Host |
| 502 或 503 | Tandem 没起来或不健康：看 Deployments 和 Logs |
| 连不上 | 这台不是 Traefik 所在的主节点，或者 Traefik 没在运行 |

再在外部看是谁在回应，`Server: openresty` 表示响应来自公司的前端代理：

```bash
curl -vI http://tandem.mspbots.ai
```

**4. 用命令行建系统级 key**（运行 api 的节点，已在网页上建了就跳过）：Dokploy 把应用部署成 Swarm 服务，服务名就是 App Name；镜像里没有 shell，直接用 `docker exec` 执行 `/api`。完整的 key 只输出这一次。

多节点时先在 Dokploy 所在的服务器上查容器在哪个节点，再登录那个节点：

```bash
docker service ps <App Name> --filter desired-state=running --format "{{.Node}}"
```

在那个节点上查容器名：

```bash
docker ps --filter "name=<App Name>" --format "{{.Names}}"
```

再建 key：

```bash
docker exec <容器名> /api keys create --name entry --permissions system.organizations.write,system.members.write,system.members.read,system.keys.write,system.conversations.read
```

**5. 更新部署**：没有命令。在 Dokploy 点 **Deploy**，或按[推送后自动部署](#推送后自动部署)配好后推送到 `main`。

**6. 本机启动和关闭**（本机，仓库根目录，PowerShell）：

构建并启动，不在国内时去掉前两个 `$env:`：

```powershell
$env:GOPROXY='https://goproxy.cn,direct'; $env:npm_config_registry='https://registry.npmmirror.com'; docker compose -f deploy/compose.yaml up -d --build
```

看日志：

```powershell
docker compose -f deploy/compose.yaml logs -f api
```

停止：

```powershell
docker compose -f deploy/compose.yaml down
```
