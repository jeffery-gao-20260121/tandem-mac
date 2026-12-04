# AGENTS.md

本仓库的规范，写代码和文档前先读。项目说明见 [README.md](README.md)，各层的详细设计在 [docs/layers/](docs/layers/)。

## 编码规范

- 语言：文档用中文；代码一律用英文，包括标识符、接口、参数、命令、日志、错误信息、接口返回的文字、契约里的说明和示例数据；界面文字按[国际化](#国际化)放进语言包，代码里的中文只出现在中文语言包里。
- 命名：用行业通用的英文单词，优先一个单词，语义清晰；一个单词说不清时再组合；不用缩写和生造词。
- 注释：不写，靠命名和结构表达意图，导出的符号也不写文档注释；只保留编译指令和生成代码自带的标记。
- 简单：职责清晰，高内聚低耦合；不重复，不过度抽象；参数通用、可扩展；先做最小的完整方案。
- 复用：优先用成熟的开源库，不自研同类功能。
- 接口：遵循 HTTP 和 OpenAPI 的通行做法，命名统一、语义清晰，兼顾兼容和扩展。
- 不留冗余：不加用不到的代码、配置、环境变量、字段和文档；不留空目录和占位文件；不为兼容旧代码或旧数据保留分支。
- 统一：同一个概念在代码、文案、接口和文档里用同一个词。

## 文档规范

- 分工：AGENTS.md 只写规范，即代码和文档怎么写；README.md 只写项目说明；DEPLOY.md 只写部署步骤。根目录的 README.md 是总文档，写范围、架构、关键决策、调研结论和术语，跨层的内容都在这里；根目录的 DEPLOY.md 写部署和更新的操作步骤；架构每层一份，放在 `docs/layers/`，只写该层的设计；应用目录的 README.md 写这个应用的职责、依赖、代码结构、配置和运行，部署步骤不重复写，指向 DEPLOY.md。
- 文件名：文档除 README.md、AGENTS.md、DEPLOY.md 外一律用中文。层文档与一级标题一致，如 `docs/layers/数据层.md`；图片与引用处的图题一致，如 `docs/images/总体架构.svg`。
- 图只放 SVG，统一放在 `docs/images/`：体积小、可以直接改文字、能看 diff。需要 PNG（PPT、聊天）时从 SVG 临时导出，不入库，例如 `msedge --headless=new --force-device-scale-factor=2 --window-size=<宽>,<高> --screenshot=out.png file:///…/docs/images/总体架构.svg`。
- 图片用 `<img src="…" alt="图题">` 引用，不用 `![图题](…)`：Markdown 图片语法会把路径里的中文编码成 `%E6…`，有的预览器不解码就找不到文件。
- 改变设计时先改总文档的关键决策，再同步对应的层文档。文档只写最终的架构与分层设计：不写实施计划和阶段，不保留被替换的内容和放弃的方案。
- 官方文档没写清楚、要实测的地方标【需实测】，实测后改写成结论。
- 涉及外部规范和第三方项目的结论注明版本或日期，如 MCP 2026-07-28、Langfuse 官方插件 v1.2.2、2026-11-30 查阅。

## 目录结构

```
<仓库>/
├── README.md        项目说明（总文档）
├── AGENTS.md        规范（本文）
├── DEPLOY.md        部署步骤
├── docs/            各层的详细设计和插图
├── apps/            可独立部署的应用，一个目录一个：web 和各个服务
├── packages/        TypeScript 的共享包（pnpm 工作区）
├── libs/<语言>/     同一语言的服务之间共享的代码
├── plugins/         Claude Code 插件，一个目录一个
└── deploy/          编排文件，如 compose、Kubernetes 清单
```

- 按需创建：没有内容就不建目录。
- 应用之间不引用彼此的代码，只依赖对方的接口契约。web 的写法见[路由约定](#路由约定)，服务的结构见[服务目录结构](#服务目录结构)。

`packages/` 下一个目录一个包，包名是 `@<仓库>/<目录名>`，一个包一种功能：

| 包 | 内容 | 依赖的包 |
|---|---|---|
| models | 数据模型校验层：从服务契约生成的类型和 zod 模型，和服务的 `models` 是同一份数据模型；另有契约之外手写的模型，如路由的 search 参数 | — |
| queries | 查询层：从服务契约生成的请求函数（一个接口一个）和 TanStack Vue Query 的查询、变更、查询键；另有手写的 QueryClient 配置、接口错误和失效工具 | models |
| common | 与框架无关的工具，如权限判断、文件下载 | models |
| i18n | 语言包和数字、日期格式 | — |
| composables | Vue 组合式函数，如权限、复制、语言、选项 | models、queries、common、i18n |
| shadcn | shadcn-vue 生成的基础组件和主题 | — |
| components | 业务组件：页面骨架、图表、筛选、表格、数据展示 | models、shadcn |

- 包的代码直接放在包目录下，不建 `src/`；入口是包根目录的 `index.ts`。包直接导出 TypeScript 源码，不单独构建。
- 集中导出：每一级目录都有 `index.ts`，导出这一级的文件和子目录，上一级再导出它；目录外从目录导入，不深入到目录里的文件。子目录之间会重名时（如各服务生成的代码），上一级用 `export * as <子目录> from './<子目录>'`。生成的目录以生成器的输出为准。
- `package.json` 的 `exports` 导出 `.`，按服务生成的目录再单独导出 `./<服务>`；`shadcn` 按 `components.json` 的约定一个组件一个目录，另外导出 `./components/*` 和 `./theme.css`。
- 生成：`models`、`queries` 里按服务分的目录由 Orval 从各服务的 `docs/openapi.json` 生成，配置在根目录的 `orval.config.ts`，每个服务一项：`models/<服务>` 放 zod 模型和由它推出的同名类型（`schemas.type: 'zod'`）；`queries/<服务>` 放用 fetch 的请求函数和 TanStack Vue Query 的代码（`client: 'vue-query'`），用 `schemas.importPath` 按包名引用 `models`。请求失败时抛出带 `status` 和 `info`（错误响应体）的 Error，成功时直接返回数据（`override.fetch` 的 `forceSuccessResponse: true`、`includeHttpResponseReturnType: false`）。契约变了就在根目录运行 `pnpm generate`；生成的目录提交、不手改，也不放手写的文件。
- 依赖只沿上表的方向，不反向、不循环；应用按需依赖包。
- 应用的 `src/` 下的目录同样集中导出；`routes/` 里的路由文件例外，因为文件路由里每个文件都是路由，其中的 `-components/` 照常集中导出。

## 服务目录结构

`apps/` 下的 Go 和 Python 服务都按下面的结构组织，两种语言的层和名字相同：

```
<服务>/
├── <代码>/
│   ├── api/             路由、处理函数、中间件
│   ├── models/          数据模型校验层：接口的请求、响应和校验规则
│   ├── services/        应用服务
│   ├── domain/          领域类型和规则，不做 I/O
│   ├── schemas/         表：一张表一个类型
│   ├── repositories/    读写服务自己的数据
│   ├── clients/         调用别人的系统
│   ├── tasks/           后台任务和定时任务
│   └── app/             读配置、组装各层、启动和关闭
├── migrations/          表结构的变更历史
├── queries/             Go：sqlc 的查询 SQL
├── tests/               Python：测试
├── docs/openapi.json    接口契约，从代码生成后提交
└── README.md            职责、依赖、代码结构、配置、运行和部署
```

- `<代码>`：Go 是 `internal/`，入口 `main.go` 放在服务根目录；Python 是 `src/<服务>/`，包名就是服务名，入口是包里的 `main.py`，在 `pyproject.toml` 的 `[project.scripts]` 里登记成命令。
- 入口提供命令行：`serve` 启动服务，`openapi` 输出接口契约，其余是服务自己的命令。
- 构建文件放在服务根目录：Go 是 `go.mod`、`sqlc.yaml`、`.golangci.yml`、`Dockerfile`，Python 是 `pyproject.toml`、Alembic 的配置、`Dockerfile`。

| 目录 | 放什么 | Go / Python |
|---|---|---|
| `api` | `routes` 文件集中登记路由：方法、路径、operationId、tag、摘要、错误码；处理函数按资源分文件，只取参数、调服务、写响应；中间件；当前调用方等请求级依赖 | huma，用 humago 接标准库的 `ServeMux` / FastAPI |
| `models` | 数据模型校验层：接口的请求、响应和校验规则；契约里的数据结构从这里生成 | 结构体加 `json`、`doc`、`enum`、`minimum` 等标签 / Pydantic，`extra="forbid"` |
| `services` | 应用服务，一个用例一个方法，参数用结构体，不堆位置参数；收发 `models` 的类型，负责和 `schemas` 互相转换 | — |
| `domain` | 实体、值对象、跨对象的规则、领域事件，以及领域需要、由 `repositories` 或 `clients` 实现的接口；不做 I/O | — |
| `schemas` | 表对应的结构，一张表一个类型 | sqlc 从 `migrations` 生成，开 `emit_db_tags` / SQLAlchemy 2 声明式 |
| `repositories` | 服务自己的数据（数据库、向量库、对象存储）：查询、写入、事务、加锁；收发 `schemas` 的类型 | 调用 sqlc 生成的查询；可选的筛选条件也写在查询里，如 `(@tag = '' OR …)`，由参数决定是否生效 / SQLAlchemy 会话 |
| `clients` | 别人的系统：其他服务、模型、第三方 API、git、身份提供方；一个系统一个文件 | — |
| `tasks` | 后台任务、定时任务、队列；只调用 `services` | River / 按需选择 |
| `app` | 读配置、组装各层、创建 HTTP 服务、启动和关闭；只被入口和测试引用 | — |

- 依赖方向：`api`、`tasks` → `services` → `repositories`、`clients`；`repositories` → `schemas`。`models` 只在 `api`、`services` 里用，`schemas` 只在 `services`、`repositories` 里用：表结构不出现在接口层，接口结构不出现在数据层。`domain` 不依赖任何层，各层都可以引用它；`models`、`schemas` 除 `domain` 外不引用其他层。
- 表只手写一份：Go 手写 `migrations/` 和 `queries/` 里的 SQL，用 `sqlc generate` 生成 `schemas`；Python 手写 `schemas`，用 Alembic 自动生成迁移，检查后提交。迁移只向前，随服务发布，启动时加锁执行。
- 契约只手写一份：`openapi` 命令从 `models` 和路由登记生成 `docs/openapi.json`，前端的 `models`、`queries` 再从它生成，见[目录结构](#目录结构)。前后端的 `models` 是同一份数据模型；服务的 `schemas` 是表，只在服务内部用，不进契约。
- 生成的代码和契约都提交、不手改，CI 检查是否最新：`sqlc diff`、`alembic check`，重新生成契约和前端的两个包后 `git diff --exit-code`。
- 命名：目录名就是包名，用一个小写英文单词；层内按资源分文件，文件名用复数，与表名、路径一致，如 `skills.go`、`skills.py`；一层太大时按功能分子目录。`models`、`schemas` 里的类型名在服务内唯一。不建 `utils`、`core` 这类看不出内容的目录，放不进某一层的代码放进用它的那一层。
- 导出：Python 每个层目录的 `__init__.py` 导出这一层对外的名字，别的层从层目录导入，如 `from <服务>.models import Skill`；服务的顶层包不汇总导出各层，避免循环导入。Go 的包就是目录，不做汇总导出。
- 配置集中在一处：配置文件或环境变量二选一，由 `app` 读取；沿用通行的和各库约定的环境变量，如 `DATABASE_URL`、`OPENAI_API_KEY`、`AWS_*`，不另造同义的变量。
- 测试：Go 的测试和代码放在一起（`_test.go`）；Python 的测试放 `tests/`，按层组织。数据库测试用环境变量指定测试库，没设置就跳过；每个测试在事务里跑，结束时回滚。

## 路由约定

web 用 TanStack Router 的文件路由（`@tanstack/router-plugin`，`target: 'vue'`，`autoCodeSplitting`），写法和 `src/` 的结构参照 TanStack Router 仓库的官方示例（examples/vue、examples/react，2026-12-02 查阅）：

- `src/` 的结构：`main.ts` 创建应用、装插件并挂载；`router.ts` 创建路由，注册路由和 `staticData` 的类型；`routes/` 下的文件就是路由，`routeTree.gen.ts` 由插件生成、不手改；`components/` 放跨路由的应用组件；`composables/` 放组合式函数（React 示例里的 `hooks/`）；`utils/` 放数据和辅助函数，如示例数据、显示规则、请求；`styles.css` 是样式入口。
- 一个路由两个文件：`<路由>.ts` 用 `createFileRoute` 声明 search 校验、`beforeLoad` 和 `staticData`；`<路由>.component.vue` 是页面组件，插件按路由自动分包。
- `__root` 是根路由：界面语言、通知、404；`_shell` 是无路径的布局路由：区域栏、导航、顶栏、命令面板。
- 页面在 `staticData` 里声明所属的区域和页面，菜单、面包屑和浏览器标题都从这里取；路径按区域分目录时，区域写在该目录的 `route.ts`。菜单定义在 `_shell/-components/menu.ts`，链接用 `linkOptions` 声明，保留类型检查。
- 没有自己内容的索引路由，在 `beforeLoad` 里抛出 `redirect`。
- 只给某个路由用的组件放在同级的 `-components/`（以 `-` 开头的目录不生成路由）；跨区域的应用组件放 `src/components/`；能在别处复用的放 `packages/components`。
- search 参数用 `packages/models` 里手写的 zod 模型校验，字段写成 `.default(x).catch(x)`：链接里可以省略，非法值回落到默认值；路由加 `stripSearchParams`，默认值不出现在地址栏。页面用 `getRouteApi(<路由 ID>)` 的 `useSearch()` 读取、`useNavigate()` 修改。

## 国际化

界面文字用 vue-i18n 的组合式 API，语言包在 `packages/i18n`，有简体中文和英文：

- `locales/zh-CN.ts` 是类型来源，`en-US.ts` 标注为同一类型，两边的键对不上时 `pnpm typecheck` 会报错。
- 语言包按需加载：启动时只加载当前语言，切换时再加载另一种。语言菜单的名称写在 `locales/index.ts` 的 `languages` 里，用这种语言自己的名称（如“简体中文”、“English”），不翻译。
- 界面文字都用 `t()` 取，不写死在模板和代码里；加文案时两个语言包同时加同一个键。
- 键按作用域分：`ui` 放多个页面共用的词，`shell` 放外壳，每种枚举一个作用域（如 `status`、`role`），其余每个页面一个作用域。
- 数据里只放枚举值和中性的时间，显示时再翻译和格式化；计数用 vue-i18n 的复数写法；要把加粗的数字嵌进句子时用 `I18nT`。
- 客户自己的数据和标识（名称、对话、文档、日志等）和技术标识（模型名、文件路径、cron 表达式、时区名）不翻译。

## 语言约定

- TypeScript 和 Vue：
  - Vue 单文件组件用 `<script setup lang="ts">`；样式只写 Tailwind CSS 的类，不写 `<style>`，主题变量在 `packages/shadcn/theme.css`。
  - 组件用 shadcn-vue（reka-ui），shadcn-vue 有的不自己写；路由、查询、表格用 TanStack，样式用 Tailwind CSS，图标用 Lucide；图表用 Unovis，Unovis 没有的图形用 d3 的子模块扩展，和 Unovis 共用同一份 d3，不引用整个 `d3` 包。
  - 按需加载：路由按页面分包；图表、较重的对话框和抽屉用异步组件，首屏以下的内容进入可视区域再渲染；首屏要的数据在路由加载时预取，不串行等待。
  - 依赖写在用到它的包或应用的 `package.json` 里，写具体版本，不用 `catalog:`；工作区内的包写 `workspace:*`。
  - TypeScript 用 7；含 `.vue` 的包（`components`、`shadcn`、`apps/web`）用 6，因为 vue-tsc 3.3 还不支持 7。
  - 类型检查在根目录运行 `pnpm typecheck`，各包分别跑 `tsc --noEmit` 或 `vue-tsc --noEmit`。
- Go：日志用 `log/slog`，数据库驱动用 pgx，迁移用 goose，命令行用 cobra，各层用的库见[服务目录结构](#服务目录结构)；同名的包同时导入时用固定的别名；在服务目录运行 `go test ./...`、`golangci-lint run ./...` 和 `sqlc diff`。
- Python：用 uv 管理依赖和运行，命令行用 typer，各层用的库见[服务目录结构](#服务目录结构)；格式和 lint 用 ruff，测试用 pytest：`uv run ruff format`、`uv run ruff check`、`uv run pytest`。

## 接口约定

- 插件和外部应用的接口 `/v1/*`、网站接口 `/api/*` 都遵守[接入层.md 的通用约定](docs/layers/接入层.md#通用约定)：JSON、带时区的 ISO 8601 时间、`X-Request-Id`、错误格式 `{"error": {"code": "…", "message": "…"}}`。
- 契约是 `apps/api/docs/openapi.json`，由 api 的 `models` 和路由登记生成；web 的 `models`、`queries` 从它生成，见[目录结构](#目录结构)。

## 插件

- `plugins/` 下一个目录一个 Claude Code 插件，不属于 pnpm 工作区，也不套服务目录结构；根目录的 `.claude-plugin/marketplace.json` 登记它们。
- Python 3.12；脚本用 PEP 723 在文件头声明依赖，用 `uv run --script` 运行；测试在插件目录运行 `uv run --group dev pytest`。
- fork 来的上游文件原样保留，改动放在我们自己的模块里，按名字调用上游的函数。插件里的文字（清单、skill、脚本输出、README）直接写英文，和上游一致，不走语言包。
