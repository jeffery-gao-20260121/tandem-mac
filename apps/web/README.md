# 报表网站

Tandem 的展示层，只负责界面：员工、经理、管理层、管理员、对话审阅者、系统管理员各自的页面。Vue 3 单页应用，数据只来自 api 的 `/api/*`，权限都在 api 判断；构建产物是静态文件，打进 api 的镜像，由 api 提供。

- 设计（登录、导航、模拟成员、页面、显示规则、网站接口）：[展示层.md](../../docs/layers/展示层.md)。
- 代码结构和写法：[AGENTS.md](../../AGENTS.md#web-的代码结构)。

## 依赖

| 依赖 | 用途 |
|---|---|
| api 的 `/api/*` | 全部数据和登录：未登录时进登录页 `/login`，按 `/api/auth/methods` 显示开放的登录方式；“用 OIDC 登录”跳到 `/api/auth/login`，系统管理员的密码表单调用 `/api/auth/admin`，回调和一次性登录链接都由 api 的 `/api/auth/*` 处理 |
| 工作区的包 | common、components、composables、i18n、models、queries、shadcn，分工见 [AGENTS.md](../../AGENTS.md#目录结构)；models 和 queries 里的 `api` 从 api 的契约生成 |

主要的库：Vue 3.5、Vite 8、TanStack Router（文件路由、按路由分包、开发工具）、TanStack Query（全部服务端数据）、TanStack Form（表单状态和校验，规则取生成的 zod 模型）、TanStack Table（行选择和批量操作）、shadcn-vue（reka-ui：单元树用 Tree，长列表用 Listbox 的虚拟滚动）、Tailwind CSS 4、tailwind-scrollbar、vue-i18n 11、vue-sonner、VueUse（元素尺寸、进入可视区域）、Unovis（通过 shadcn-vue 的 chart 组件：趋势、柱状、环形）、d3-scale 和 d3-array（Unovis 没有的热力图、漏斗、分段条，和图表纵轴的刻度；与 Unovis 共用同一份 d3）、Lucide。

## 配置

没有配置项和环境变量。界面语言默认跟随浏览器，在顶栏切换后保存在浏览器的 localStorage（`tandem.language`）。

## 运行

在仓库根目录：

```
pnpm install
pnpm dev           # 开发服务器，http://localhost:5173
pnpm build         # 构建到 apps/web/dist，并做类型检查
pnpm typecheck     # 所有包的类型检查
pnpm generate      # api 的契约变了以后，重新生成 models、queries 里的 api
```

- 开发服务器把 `/api` 代理到 `http://localhost:39300`，先按 [apps/api](../api/README.md) 在 39300 端口启动 api，并把它的 `BASE_URL` 设为 `http://localhost:5173`，登录回调和一次性登录链接才会回到开发服务器。
- 开发服务器右下角是 TanStack Router 的开发工具，生产构建里不包含。

## 部署

不单独部署：api 的镜像在构建时执行 `pnpm build`，把 `dist` 放进镜像，由 api 提供。步骤见 [DEPLOY.md](../../DEPLOY.md)。
