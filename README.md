# Tandem

Tandem 把员工的 Claude Code 使用情况汇总到公司：员工电脑上的插件采集使用统计和完整对话，经 api 写入统计库和私有 Langfuse。员工在报表网站看自己的报表，管理层看授权范围内的报表；对话只有管理员能在网站上看，并且可以一键关闭上传。员工另有两个本机命令：生成本周 AI 周报、搜索以前的对话。

本文是项目的总文档；架构每一层的详细设计在 [docs/layers/](docs/layers/) 下单独成文。

> 背景：员工各用各的 Claude，公司看不到谁在用、用了多少、用在哪里，有人的订阅额度用不完。Tandem 分五层：AI 使用、上下文、任务、Agent、对外，本项目属于“AI 使用”这一层。

## 目录

- [范围](#范围)
- [总体架构](#总体架构)：组件与部署、代码结构、端到端流程、数据去向、运维
- [设计原则](#设计原则)
- [关键决策](#关键决策)
- [调研结论](#调研结论)：账号类型、全员推广、额度百分比
- [术语](#术语)
- [文档约定](#文档约定)
- [来源](#来源)

## 范围

覆盖 Windows 电脑上用公司 claude.ai 账号登录的 Claude Code：命令行、VS Code 和 JetBrains 插件、Desktop 的 Code 模式。插件由 Claude 组织统一安装。不在范围内：

- macOS 和 Linux 电脑；
- 用 Console API key 登录的 Claude Code：收不到组织插件；
- claude.ai 网页和 Claude Desktop 的 Chat 模式：这两处不触发 hook；
- 桌面客户端、额度百分比（见[额度百分比](#额度百分比)）；
- Langfuse 的部署和运维：由 SRE 负责；
- Teams 和邮件聚合；
- 公司 skill 库及其查重、升级；
- 教练、上下文层、用途分类。

## 总体架构

<img src="docs/images/总体架构.svg" alt="总体架构">

| 层 | 位置 | 职责 | 详细设计 |
|---|---|---|---|
| 端侧层 | 员工电脑 | 插件 tandem-plugin：读取对话记录，生成统计事件和对话 trace，断点续传；本机命令 `/tandem-weekly`、`/tandem-find`、`/tandem-login` | [端侧层.md](docs/layers/端侧层.md) |
| 接入层 | 云主机：caddy、api | caddy：TLS、web 的静态文件、转发；api 的接收网关：个人令牌和安装码鉴权、限流、字段校验，统计交给服务层，对话转发给 Langfuse，下发开关 | [接入层.md](docs/layers/接入层.md) |
| 服务层 | 云主机：api | 入库、费用估算、统计口径、报表查询、命名空间和授权、令牌、周报分享、删除申请、读取对话、开关、审计、定时任务 | [服务层.md](docs/layers/服务层.md) |
| 数据层 | 云主机、SRE 的 Langfuse、员工电脑 | 统计库（Postgres 16）；私有 Langfuse（对话 trace）；员工电脑上的发送进度、开关缓存和搜索索引 | [数据层.md](docs/layers/数据层.md) |
| 展示层 | 浏览器：web | 报表网站的界面：我的报表、我的插件、收到的周报、管理层报表、管理后台 | [展示层.md](docs/layers/展示层.md) |
| 基础设施层 | 云主机 | Docker Compose、域名和证书、密钥、CI/CD、监控、备份、运维手册 | [基础设施层.md](docs/layers/基础设施层.md) |

贯穿各层：

- 安全与隐私：数据分级、上传范围和告知、威胁和控制、访问控制、密钥管理、删除和回退，见[安全与隐私.md](docs/layers/安全与隐私.md)。

### 组件与部署

| 组件 | 部署 | 所属层 | 技术 | 职责 |
|---|---|---|---|---|
| 插件 tandem-plugin | 员工电脑；由 claude.ai 组织插件统一安装 | 端侧层 | Python 3.12 + uv，fork 自 Langfuse 官方插件，沿用上游代码 | 三个 hook 采集统计和对话、断点续传；本机命令；用安装码绑定员工 |
| caddy | 云主机容器 | 接入层 | Caddy 2 | TLS、压缩、请求体上限；提供 web 的静态文件，把接口请求转给 api |
| web | caddy 提供的静态文件 | 展示层 | Vue 3 单页应用 | 报表网站的界面 |
| api | 云主机容器 | 接入层、服务层 | Go；标准库 net/http、pgx、goose、sqlc、go-oidc（Microsoft Entra ID） | 插件接口 `/v1/*`、转发到 Langfuse 的 `/lf/*`、网站接口 `/api/*`、任务接口 `/api/jobs/*` |
| cron | 云主机容器 | 服务层 | alpine + crond + curl | 按时调用 `/api/jobs/*`：清理、沉默检测、对账 |
| db | 云主机容器 | 数据层 | Postgres 16 | 统计库 |
| Langfuse | SRE 部署和维护 | 数据层 | Langfuse 自建 | 存对话 trace；api 只配置它的地址和项目密钥 |

<img src="docs/images/部署拓扑.svg" alt="部署拓扑">

- 部署在一台 4 核 16 GB 的云主机上，只对公网开放 443。
- 员工电脑和浏览器只连 Tandem 的域名，不直接连 Langfuse；对话的写入、读取和删除都经过 api。
- 监控用 Uptime Kuma，CI 用仓库所在平台自带的，见[基础设施层.md](docs/layers/基础设施层.md)。
- 技术选型按本系统的需要定，不受公司现有应用框架约束；应用框架可以换，接口和数据模型不变。

### 代码结构

一个 pnpm 工作区：应用放 `apps/`，共享的包放 `packages/`，一个包一种功能；Claude Code 插件放 `plugins/`。`apps/api` 是 Go 模块，不属于 pnpm 工作区。

```
tandem/
├── README.md               项目的总文档（本文）
├── AGENTS.md               代码约定：目录结构、路由、语言、接口、代码风格
├── docs/
│   ├── layers/             各层的详细设计
│   └── images/             插图，只放 SVG
├── apps/
│   ├── web/                报表网站的界面：Vue 3 单页应用
│   └── api/                插件接口、转发到 Langfuse、网站接口、任务接口：Go
├── packages/
│   ├── models/             zod 模型：领域对象、接口契约、路由的 search 参数
│   ├── queries/            接口请求和 TanStack Query 查询
│   ├── common/             与框架无关的工具：权限判断、文件下载
│   ├── i18n/               语言包（中文、英文）和数字、日期格式
│   ├── composables/        Vue 组合式函数：权限、复制、导出、语言、选项
│   ├── shadcn/             shadcn-vue 基础组件和主题
│   └── components/         业务组件：页面骨架、图表、筛选、表格
├── plugins/
│   └── tandem-plugin/      Claude Code 插件：fork 自 Langfuse 官方插件，Python 3.12 + uv
├── .claude-plugin/
│   └── marketplace.json    插件市场 mspbots，登记 plugins/ 下的插件，claude.ai 组织插件从这里同步
├── package.json            工作区脚本：dev、build、typecheck
├── pnpm-workspace.yaml
└── tsconfig.base.json      TypeScript 公共配置和各包的路径
```

- 包的分工、依赖方向和路由写法见 [AGENTS.md](AGENTS.md)；web 的结构和运行见 [apps/web/README.md](apps/web/README.md)。
- 包直接导出 TypeScript 源码，不单独构建，应用按路径引用。
- 网站接口的契约写在 `models` 里，web 按它校验，api 用 Go 实现同样的字段和类型；统计库的表结构是 api 里的 SQL 迁移，查询由 sqlc 生成。api 的结构和运行见 [apps/api/README.md](apps/api/README.md)。
- 插件的结构见[端侧层.md](docs/layers/端侧层.md#插件结构)，测试和合并上游见 [plugins/tandem-plugin/README.md](plugins/tandem-plugin/README.md)。claude.ai 组织插件从本仓库的插件市场同步，员工电脑从 claude.ai 拿到插件，不直接访问本仓库。

### 端到端流程

员工从安装到出现在报表里，经过下面几个流程：

| 流程 | 何时 | 在哪 | 做什么 |
|---|---|---|---|
| [组织下发](docs/layers/端侧层.md#组织下发) | 上线时设一次 | claude.ai 后台、员工电脑 | 管理员在 claude.ai 的组织插件里同步本仓库的插件市场，把 tandem-plugin 设为 Required；IT 给每台电脑预装 uv → 员工用公司的 claude.ai 账号登录 Claude Code 时插件自动同步 |
| [绑定](docs/layers/端侧层.md#tandem-login) | 员工第一次使用，或换电脑、令牌失效时 | Claude Code、报表网站 | 员工在 Claude Code 里运行 `/tandem-login` → 用公司 Microsoft 账号登录网站，在“我的插件”生成安装码，交给 Claude 换取个人令牌 → 重开 Claude Code，用一轮后“我的插件”显示最后上报时间 |
| [统计上报](docs/layers/接入层.md#post-v1events) | 一轮被下一次提问或会话结束确认完成后 | Stop hook → api → 统计库 | Stop hook 读取新增的对话记录，按官方插件的规则切分轮次，生成统计事件，调用 `POST /v1/events`；api 校验令牌和字段后入库，并算出估算费用，报表立刻能看到 |
| [内容上报](docs/layers/接入层.md#lf-内容转发) | 每轮对话结束，内容通道开着时 | Stop hook → api → Langfuse | 同一个 Stop hook 在子进程里运行官方插件的 hook，按官方格式生成 trace，发到 `/lf/*`；api 把个人令牌换成 Langfuse 项目密钥再转发 |
| [断网补发](docs/layers/端侧层.md#发送和断点续传) | 发送失败后 | 插件 | 统计事件留在待发列表，下一轮或下次启动时补发，发完再上传对话；Claude Code 保留 30 天的对话记录，补发从记录里取 |
| [开关](docs/layers/服务层.md#开关policies) | 管理员修改默认值或某个命名空间的开关 | 管理后台 → api → 插件 | api 立即生效，按员工所在的命名空间取开关，内容通道关闭时直接丢弃对话；插件下次启动时拉到新的开关 |
| [看报表](docs/layers/展示层.md#页面) | 随时 | web → api → 统计库 | 员工和管理层登录网站，api 按授权范围查询统计库 |
| [看对话](docs/layers/展示层.md#管理后台-admin) | 排查问题时 | web → api → Langfuse | 管理员在“对话”页面按人和时间找到会话；api 用项目密钥调用 Langfuse API 读取，每次查看记入审计 |
| [删除](docs/layers/服务层.md#删除申请) | 员工提交申请 | 管理后台 → api | 管理员处理：删除统计库和 Langfuse 里的数据、吊销令牌、记入审计 |

### 数据去向

| 数据 | 级别 | 存在哪里 | 谁能看 | 保留多久 |
|---|---|---|---|---|
| 使用统计 | 内部 | 统计库 | 本人；有查看授权的人看授权范围内的人 | 2 年 |
| 对话内容 | 机密 | 私有 Langfuse | 管理员，在报表网站上查看 | 90 天 |
| 周报分享 | 内部 | 统计库 | 本人和本人的经理 | 2 年 |
| 令牌和各类密钥 | 秘密 | 员工电脑的系统钥匙串、api 的 `.env` | — | 吊销或轮换为止 |
| 发送进度、搜索索引 | 个人 | 员工电脑 | 本人 | 卸载插件即删除 |

### 运维

- 巡检：每天看沉默名单、接收失败率和备份结果；每周用 Claude 官方看板核对活跃人数和会话数。
- 关闭内容通道：在管理后台关闭，立即生效。
- 令牌：员工可以自己吊销；员工停用时，系统自动吊销他的全部令牌。
- 故障：api 不可用时，员工照常使用 Claude Code，恢复后插件自动补发。

各类操作的步骤见[基础设施层.md](docs/layers/基础设施层.md#运维手册)。

## 设计原则

- 沿用上游：采集器和内容通道都跟 Langfuse 官方插件保持一致，只改上报地址、身份和服务端开关。
- 统计和内容分开：统计通道只含白名单字段，不含邮箱和原文；内容通道可以一键关闭，关闭后对话不离开员工电脑。
- 身份由登录确定：个人令牌用网站登录后生成的安装码换取，员工无法冒用别人的邮箱，令牌可以吊销。
- 密钥不下发：能读全部对话的 Langfuse 项目密钥只在 api 上，员工电脑和浏览器都拿不到。
- 不打扰使用：hook 一律 exit 0，只有 SessionEnd 在前台运行且最多 5 秒；api 不可用时照常使用，恢复后从断点补发。
- 报表只读统计库：报表页面只显示统计数字；关掉内容通道后报表照常可用。
- 能看的人尽量少：授权按命名空间给，只覆盖需要的范围；对话只有管理员能看，并且只能看授权范围内的人，管理层只看统计数字；查看对话、管理操作和导出都记入审计。
- 归属通用：人员归属用命名空间表示，层级和叫法都不固定；授权和开关都挂在路径前缀上，下级继承，不为部门、小组等具体形态写死字段。

## 关键决策

| # | 决策 | 原因 | 详细设计 |
|---|---|---|---|
| 1 | 统计和内容分成两条通道 | 内容可以单独关闭；统计通道只含白名单字段，关掉内容通道后对话不离开员工电脑 | [端侧层.md](docs/layers/端侧层.md#统计事件) |
| 2 | 完整对话上传私有 Langfuse，可以一键关闭 | 排查问题要看完整对话；关闭后只剩统计通道 | [安全与隐私.md](docs/layers/安全与隐私.md#回退) |
| 3 | 采集器 fork Langfuse 官方插件 | 上游会持续跟进 Claude Code 对话记录格式的变化 | [端侧层.md](docs/layers/端侧层.md#插件结构) |
| 4 | 内容通道完全沿用官方插件：采集范围、格式和截断都和上游一致，不做脱敏 | 和上游一致，合并上游更新时改动少 | [端侧层.md](docs/layers/端侧层.md#对话-trace) |
| 5 | web 只做界面，api 负责全部接口和到 Langfuse 的转发 | 界面构建成静态文件，由 caddy 直接提供；鉴权、业务和密钥都集中在 api | [组件与部署](#组件与部署) |
| 6 | 插件只连 api，由 api 转发到 Langfuse | 项目密钥能读全部对话，不能放到每台电脑上；身份由令牌决定 | [接入层.md](docs/layers/接入层.md#lf-内容转发) |
| 7 | Langfuse 用 SRE 维护的实例，api 只配置地址和项目密钥 | 不用自己部署和运维 Langfuse | [数据层.md](docs/layers/数据层.md#私有-langfuse-的数据) |
| 8 | 对话只在报表网站上给管理员看：api 用 Langfuse 项目密钥读取，不另外管理 Langfuse 账号 | 谁能看对话由授权决定；项目密钥只在 api，浏览器拿不到 | [展示层.md](docs/layers/展示层.md#管理后台-admin) |
| 9 | 报表只读统计库 | Langfuse 没有“只看自己”的权限，也不是报表数据库；关掉内容通道后报表照常可用 | [数据层.md](docs/layers/数据层.md#数据约定) |
| 10 | 只用 SessionStart、Stop、SessionEnd 三个 hook，工具数据从对话记录里取 | 对话记录里已有全部工具信息；不必每次调用工具都多起一个进程，Windows 上不拖慢工具调用 | [端侧层.md](docs/layers/端侧层.md#hook-处理流程) |
| 11 | 网站登录后用一次性安装码换取个人令牌 | 按员工鉴权；员工无法冒用别人的邮箱；令牌可以吊销 | [接入层.md](docs/layers/接入层.md#安装码) |
| 12 | 断点续传靠对话记录加进度文件 | Claude Code 本来就保留 30 天的记录，不用另建本地数据库或队列 | [端侧层.md](docs/layers/端侧层.md#发送和断点续传) |
| 13 | 本机命令在员工当前会话里以 skill 方式运行，重活交给本机脚本 | 不另起进程，用量自然计入统计 | [端侧层.md](docs/layers/端侧层.md#本机命令) |
| 14 | 费用按 API 标价估算；API key 账号次日再用 Admin API 对账 | 官方数据延迟 4–24 小时，报表要在使用后 20 分钟内看到数据 | [服务层.md](docs/layers/服务层.md#费用估算pricing) |
| 15 | 不做额度百分比 | 要读取员工本机的登录凭据、调用非公开接口，安全上不可取；Team 席位没有官方渠道 | [额度百分比](#额度百分比) |
| 16 | 插件只由 claude.ai 组织插件安装，设为 Required | 在 claude.ai 后台设一次就下发到全员，不用动每台电脑；员工首次使用时运行 `/tandem-login` 绑定身份 | [端侧层.md](docs/layers/端侧层.md#组织下发) |
| 17 | 单机 Docker Compose 部署 | 规模小，部署快 | [基础设施层.md](docs/layers/基础设施层.md) |
| 18 | 文档：总文档一份 + 每层一份；图片只存 SVG | 便于整体阅读；SVG 体积小、可改文字、能看 diff | [文档约定](#文档约定) |
| 19 | 人员归属用命名空间表示，参照 skillroute：路径如 `rd/platform`，`*` 表示全部；授权和开关挂在路径前缀上，授权向下继承，开关取最长的匹配前缀 | 层级和叫法都不固定，部门、小组、项目组、地区都能表示；负责人只看自己的范围；某个范围可以单独设报表时区或关内容通道；新增层级或开关不用改表结构 | [服务层.md](docs/layers/服务层.md#命名空间和授权namespaces) |
| 20 | api 用 Go 实现，按 Go 社区通行的工程结构（`cmd/`、`internal/`）组织；统计库的表结构用 goose 的 SQL 迁移，查询用 sqlc 生成；用 Langfuse 项目的 API key 访问 Langfuse，读对话用 v2 观测接口 | 编译成一个静态二进制，镜像小、启动快；标准库自带 HTTP 服务、反向代理和跨站请求保护，依赖少；表结构只有一份，查询和表对不上时生成代码就会报错；Langfuse v4 起旧的读取接口已弃用 | [apps/api/README.md](apps/api/README.md) |

## 调研结论

以下结论依据 2026-11-30 查阅的官方文档，链接见[来源](#来源)。

### 账号类型

| | Team 席位 | Console 组织的个人 API key |
|---|---|---|
| 计费 | 每个席位包月，额度内不按美元计费 | 按 token 计费 |
| 报表里的“费用” | token × API 标价，标注“估算” | 实时显示同样的估算；另外可以加次日的 Admin API 账单口径对账 |
| 额度百分比 | 有意义，但不做（见[额度百分比](#额度百分比)） | 不适用，API 只有速率限制 |
| 全员强制安装 | 服务端托管设置、claude.ai 组织插件、托管设置文件、MDM | 只能用托管设置文件或 MDM |

api 和报表对两种账号的处理完全一样，人员名单里记一列“账号类型”就够了。插件只由组织下发，用 Console API key 登录的 Claude Code 收不到，见[范围](#范围)。

### 全员推广

结论：插件只走 claude.ai 组织插件安装。下面几条路径都能强制安装，并且都会覆盖整个组织，因为 Team 版没有用户组：

| 路径 | 适用账号 | 怎么做 | 效果 |
|---|---|---|---|
| 服务端托管设置 | Team、Enterprise | Owner 在 claude.ai 后台 Organization settings > Claude Code > Managed settings 里写入 `extraKnownMarketplaces` 和 `enabledPlugins` | 员工下次启动 Claude Code 时自动安装，自己关不掉 |
| claude.ai 组织插件（采用） | Team、Enterprise | 在 Organization settings > Plugins & skills 里同步插件仓库，设为 Required | 员工用 claude.ai 账号登录 Claude Code v2.1.273 或更高版本时，插件会同步到命令行；插件不能有顶层 `bin/` 目录 |
| 托管设置文件 / MDM | 所有账号（API 组织只能用这一条） | 每台电脑写入 `C:\Program Files\ClaudeCode\managed-settings.json`，或者通过 MDM 下发 | 效果同上；写入需要管理员权限 |

组织插件只负责装插件，还有两件事要配套解决，做法见[端侧层.md](docs/layers/端侧层.md#组织下发)：

- 运行环境：由 IT 统一预装 uv，并配置 PyPI 和 Python 的镜像。
- 个人令牌：组织下发的插件没有令牌，插件提供 `/tandem-login`，员工首次使用时在网站登录、生成安装码，换取令牌。

### 额度百分比

结论：不做。

- Team 席位拿不到官方数据：官方状态栏的 `rate_limits`（5 小时和 7 天的已用百分比）只提供给 Pro、Max、Ultra 个人订阅。
- Claudometer 的接口不可靠：它用的 `GET https://api.anthropic.com/api/oauth/usage` 是非公开接口，需要员工本人的 OAuth 令牌，而且有限流。
- 没有安全的取数方式：本方案没有桌面客户端，能拿到令牌的唯一办法是读取 Claude Code 存在本机的登录凭据，安全上不可取。
- API key 账号不适用：这类账号只有速率限制，没有额度可言。

## 术语

| 术语 | 含义 |
|---|---|
| 会话 | Claude Code 的一次会话，对应一个会话 ID |
| 轮 | 员工的一次提问，加上 Claude 对它的完整回答 |
| 统计通道 | 只含白名单字段的统计事件，发往 `/v1/events` |
| 内容通道 | 完整的对话 trace，经 `/lf/*` 转发到 Langfuse |
| 个人令牌 | 以 `tdm_` 开头，绑定一名员工，插件用它上报 |
| 安装码 | 10 分钟内有效的一次性码，用来换取个人令牌 |
| web | 报表网站的界面，构建成静态文件 |
| api | Tandem 的接口服务：插件接口、到 Langfuse 的转发、网站接口、任务接口 |
| 网关 | api 里接收插件数据的部分：`/v1/*` 和 `/lf/*` |
| 人员名单 | 员工的命名空间、经理、账号类型等清单 |
| 命名空间 | 人员的归属，用路径表示，如 `rd/platform`：每段是一级，层级不限 |
| 前缀 | 路径开头的若干段，按整段匹配：`rd` 覆盖 `rd/platform`，不覆盖 `rd2`；`*` 表示全部命名空间 |
| 授权 | 把一个前缀上的角色（查看、维护、管理）授给用户或命名空间，对前缀下的全部命名空间生效 |
| 管理员 | 在某个前缀上有管理授权的人；`*` 上的管理员管全部 |
| 开关 | 挂在前缀上的服务端设置，取最长的匹配前缀；`*` 上的是默认值 |
| 估算费用 | token 数 × API 标价 |
| 沉默 | 以前经常有数据、最近突然没有，可能是插件出了问题 |

## 文档约定

- 文档结构：本文是唯一的总文档，跨层的结论、决策、调研都写在这里；架构每层一份，放在 docs/layers/，只写该层的设计。
- 文件名：文档除 README.md、AGENTS.md 外一律用中文。层文档与一级标题一致，如 `docs/layers/端侧层.md`；图片与引用处的图题一致，如 `docs/images/总体架构.svg`。
- 图只放 SVG，统一放在 docs/images/：体积小、可以直接改文字、能看 diff。需要 PNG（PPT、聊天）时从 SVG 临时导出，不入库，例如 `msedge --headless=new --force-device-scale-factor=2 --window-size=1600,850 --screenshot=out.png file:///…/docs/images/总体架构.svg`。
- 图片用 `<img src="…" alt="图题">` 引用，不用 `![图题](…)`：Markdown 图片语法会把路径里的中文编码成 `%E6…`，有的预览器不解码就找不到文件。
- 正文用中文；代码标识符、API、参数、命令用英文。
- 改变设计时先改[关键决策](#关键决策)，再同步对应的层文档。文档只写最终的架构与分层设计：不写实施计划和阶段，不保留被替换的内容和放弃的方案。
- 官方文档没写清楚、要实测的地方标【需实测】，实测后改写成结论。
- 涉及外部规范和第三方项目的结论注明版本或日期，如 Claude Code v2.1.273、Langfuse 官方插件 v1.2.2、2026-11-30 查阅。

## 来源

- Claude Code（2026-11-30 查阅）：[hook](https://code.claude.com/docs/en/hooks) · [插件清单（userConfig、`CLAUDE_PLUGIN_DATA`、exec 形式）](https://code.claude.com/docs/en/plugins-reference) · [组织内管理插件](https://code.claude.com/docs/en/plugins/org) · [服务端托管设置](https://code.claude.com/docs/en/server-managed-settings) · [状态栏字段](https://code.claude.com/docs/en/statusline) · [费用和 `/usage`](https://code.claude.com/docs/en/costs) · [分析看板](https://code.claude.com/docs/en/analytics)
- claude.ai（2026-11-30 查阅）：[组织插件](https://claude.com/docs/plugins/admin)
- Langfuse：[官方插件 Claude-Observability-Plugin](https://github.com/langfuse/Claude-Observability-Plugin)（v1.2.2，2026-10-26 的提交）· [权限](https://langfuse.com/docs/administration/rbac)（2026-11-30 查阅）· [公开 API](https://langfuse.com/docs/api-and-data-platform/features/public-api) · [v2 观测接口](https://langfuse.com/docs/api-and-data-platform/features/observations-api) · [OpenAPI](https://cloud.langfuse.com/generated/api/openapi.yml)（2026-12-01 查阅）
