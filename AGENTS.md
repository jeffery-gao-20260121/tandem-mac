# AGENTS.md

本仓库的约定，写代码前先读。项目的总文档见 [README.md](README.md)，各层的详细设计在 [docs/layers/](docs/layers/)。

## 目录结构

pnpm 工作区：`apps/` 下一个目录是一个可独立部署的应用，`packages/` 下一个目录是一个共享包，包名是 `@tandem/<目录名>`。一个包一种功能：

| 包 | 内容 | 依赖的包 |
|---|---|---|
| models | zod 模型：领域对象、接口契约（路径、方法、入参、出参）、路由的 search 参数 | — |
| queries | 按 models 的契约发请求、校验响应；TanStack Query 的查询和失效 | models |
| common | 与框架无关的工具：权限判断、文件下载 | models |
| i18n | 语言包和数字、日期格式 | — |
| composables | Vue 组合式函数：权限、复制、导出、语言、选项 | models、queries、common、i18n |
| shadcn | shadcn-vue 生成的基础组件和主题 | — |
| components | 业务组件：页面骨架、图表、筛选、表格、数据展示 | models、shadcn |

- 包内 `src/` 按功能分子目录，每个子目录一个 `index.ts`，包的 `src/index.ts` 汇总导出；`components` 按组件类别分目录，如 `chart/`、`filter/`、`table/`。`shadcn` 按 `components.json` 的约定一个组件一个目录，从 `@tandem/shadcn/components/<组件>` 导入。
- 包直接导出 TypeScript 源码，不单独构建。类型检查靠 `tsconfig.base.json` 的 `paths`，新增包时在这里登记；应用的 Vite 用通配别名指向 `packages/<包>/src/index.ts`。
- 依赖只沿上表的方向，不反向、不循环；应用按需依赖包。
- 按需创建：某种功能没有代码就不建目录，不留空目录和占位文件。
- `plugins/` 下一个目录是一个 Claude Code 插件，不属于 pnpm 工作区；仓库根目录的 `.claude-plugin/marketplace.json` 登记它们。
- `apps/api` 是 Go 模块（`github.com/mspbots/tandem/apps/api`），没有 package.json，不属于 pnpm 工作区：`cmd/api` 是入口，`internal/` 下一个包一种功能，包名是一个单词；接口由使用方定义，入口里组装依赖和路由。

## 路由约定

报表网站用 TanStack Router 的文件路由（`@tanstack/router-plugin`，`target: 'vue'`，`autoCodeSplitting`），写法参照 TanStack Router 的官方示例：

- `src/routes/` 下的文件就是路由；`src/routeTree.gen.ts` 由插件生成，不手改。
- 一个路由两个文件：`<路由>.ts` 用 `createFileRoute` 声明 search 校验、`beforeLoad` 和 `staticData`；`<路由>.component.vue` 是页面组件，插件按路由自动分包。
- `_shell` 是无路径的布局路由：侧栏、顶栏、命令面板。`me`、`org`、`admin` 三个区域各有一个 `route.ts`，用 `staticData.area` 标出区域；页面用 `staticData.title`（i18n 键）声明标题。菜单、面包屑和浏览器标题都从这两处取。
- 没有自己内容的索引路由，在 `beforeLoad` 里抛出 `redirect`。
- 只给某个路由用的组件放在同级的 `-components/`（以 `-` 开头的目录不生成路由）；跨区域的应用组件放 `src/components/`；能在别处复用的放 `packages/components`。
- search 参数用 `packages/models` 的 zod schema 校验，字段写成 `.default(x).catch(x)`：链接里可以省略，非法值回落到默认值；路由加 `stripSearchParams`，默认值不出现在地址栏。页面用 `getRouteApi(<路由 ID>).useSearch()` 读取、`useNavigate()` 修改。
- 菜单里的链接用 `linkOptions` 声明，保留类型检查。

## 语言约定

- TypeScript：根目录和不含 `.vue` 的包用 TypeScript 7；含 `.vue` 的包（`components`、`shadcn`、`apps/web`）用 TypeScript 6，因为 vue-tsc 3.3 还不支持 TypeScript 7。
- Vue 单文件组件用 `<script setup lang="ts">`；样式只写 Tailwind CSS 的类，不写 `<style>`，主题变量在 `packages/shadcn/src/theme.css`。
- 类型检查在根目录运行 `pnpm typecheck`，各包分别跑 `tsc --noEmit` 或 `vue-tsc --noEmit`。
- Go（`apps/api`）：1.27。路由、反向代理、日志用标准库（net/http、log/slog）；导出的符号也不写文档注释。
- 统计库：表结构是 `apps/api/internal/database/migrations` 里的 goose SQL 迁移，只向前迁移，编进二进制，api 启动时执行；查询写在 `internal/database/queries`，用 sqlc 生成 pgx 代码（`sqlc generate`），生成的代码提交到仓库，不手改。在 `apps/api` 运行 `go test ./...` 和 `golangci-lint run ./...`（配置在 `.golangci.yml`）；数据库测试用 `TANDEM_TEST_DATABASE_URL` 指定测试库，没设置就跳过。
- Python（`plugins/`）：3.12；脚本用 PEP 723 在文件头声明依赖，用 `uv run --script` 运行；测试在插件目录运行 `uv run --group dev pytest`。fork 来的上游文件原样保留，改动放在我们自己的模块里，按名字调用上游的函数。插件里的文字（清单、skill、脚本输出、README）直接写英文，和上游一致，不走语言包。

## 接口约定

- 插件接口 `/v1/*` 和网站接口 `/api/*` 遵守[接入层.md 的通用约定](docs/layers/接入层.md#通用约定)：JSON、带时区的 ISO 8601 时间、`X-Request-Id`、错误格式 `{"error": {"code": "…", "message": "…"}}`。
- 网站接口的契约写在 `packages/models` 的 `api` 里，一个接口一项：路径、方法、入参和出参的 zod schema。web 用 `packages/queries` 的 `request` 按契约校验入参和响应；api 用 Go 实现同一份契约，JSON 字段名和类型跟 zod schema 保持一致。

## 代码风格

- 用户可见的文字都放进 `packages/i18n` 的语言包，不写死在代码里；中文语言包是类型来源，英文语言包保持同样的键。
- 命名用行业通用的英文单词，优先一个单词，语义清晰；避免缩写和生造词。
- 不写注释，靠命名和结构表达意图；只保留生成代码自带的标记。
- 保持简单：职责清晰，不重复，不过度抽象；参数通用、可扩展；不为兼容旧代码或旧数据保留分支。
- 优先用成熟的开源库，不自研同类功能：组件用 shadcn-vue（reka-ui），路由、查询、表格用 TanStack，样式用 Tailwind CSS。
- 不留冗余：不加用不到的环境变量、代码、schema 字段和文档。
