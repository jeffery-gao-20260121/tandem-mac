# 报表网站

Tandem 的展示层，只负责界面：员工、经理、管理层、管理员各自的页面。Vue 3 单页应用，数据只来自 api 的 `/api/*`，权限都在 api 判断；构建产物是静态文件，由 caddy 直接提供。设计（登录、导航、页面、显示规则、网站接口）见 [展示层.md](../../docs/layers/展示层.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| api 的 `/api/*` | 全部数据；未登录时跳转到 api 提供的 Microsoft 登录 |
| 工作区的包 | common、components、composables、i18n、models、shadcn，分工见 [AGENTS.md](../../AGENTS.md#目录结构)；models 里的 `api` 从 api 的契约生成 |

主要的库：Vue 3.5、Vite 8、TanStack Router（文件路由、按路由分包、开发工具）、TanStack Table、shadcn-vue（reka-ui）、Tailwind CSS 4、tailwind-scrollbar、vue-i18n 11、Unovis、Lucide。

## 代码结构

遵循仓库的[路由约定](../../AGENTS.md#路由约定)：

```
index.html
vite.config.ts               插件：Tailwind、TanStack Router（文件路由、自动分包）、Vue
src/
├── main.ts                  创建应用：装上 i18n，挂载
├── router.ts                创建路由，注册路由和 staticData 的类型
├── styles.css               Tailwind、主题、全局滚动条（细、悬停时显示）
├── routeTree.gen.ts         路由树，由 TanStack Router 插件生成
├── components/              跨区域的应用组件：Logo、时间范围 Range、范围 Scope、用量 Usage、插件状态 Health
├── composables/             useNamespaces：命名空间的显示名、层级路径、下拉选项和开关值的写法
├── utils/                   命名空间的示例数据（树、授权、开关）和计算：上下级、人数、生效的授权和开关
└── routes/
    ├── __root.*             根路由：通知、开发工具、界面语言、404
    ├── pending.*            未开通
    ├── _shell.*             应用外壳：一级菜单、二级菜单、顶栏、命令面板、页面标题
    └── _shell/
        ├── -components/     外壳组件：Rail、Navigation、Topbar、Palette，菜单定义 menu.ts
        ├── index.ts         根路径跳转到 /me
        ├── me/              我的：报表、插件、收到的周报
        ├── org/             管理层：总览、按人、个人详情、按空间（逐级查看下级命名空间）、名单，都按所选范围
        └── admin/           管理后台：命名空间和详情（授权、开关）、名单、令牌、开关、价格、删除申请、对话、沉默名单、审计
```

## 配置

没有配置项和环境变量。界面语言默认跟随浏览器，在顶栏切换后保存在浏览器的 localStorage（`tandem.language`）。

## 运行

在仓库根目录：

```
pnpm install
pnpm dev           # 开发服务器
pnpm build         # 构建到 apps/web/dist，并做类型检查
pnpm typecheck     # 所有包的类型检查
```

## 开发

- 页面目前用页面内的示例数据，还没有接 `/api/*`。
- 开发服务器右下角是 TanStack Router 的开发工具，生产构建里不包含。
