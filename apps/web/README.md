# 报表网站

Tandem 的展示层，只负责界面：员工、经理、管理层、管理员、对话审阅者、系统管理员各自的页面。Vue 3 单页应用，数据只来自 api 的 `/api/*`，权限都在 api 判断；构建产物是静态文件，打进 api 的镜像，由 api 提供。设计（登录、导航、模拟成员、页面、显示规则、网站接口）见 [展示层.md](../../docs/layers/展示层.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| api 的 `/api/*` | 全部数据和登录：未登录时进登录页 `/login`；“用 OIDC 登录”跳到 `/api/auth/login`，系统管理员的密码表单调用 `/api/auth/admin`，回调和一次性登录链接都由 api 的 `/api/auth/*` 处理 |
| 工作区的包 | common、components、composables、i18n、models、queries、shadcn，分工见 [AGENTS.md](../../AGENTS.md#目录结构)；models 和 queries 里的 `api` 从 api 的契约生成 |

主要的库：Vue 3.5、Vite 8、TanStack Router（文件路由、按路由分包、开发工具）、TanStack Query（全部服务端数据）、TanStack Form（表单状态和校验，规则取生成的 zod 模型）、TanStack Table、shadcn-vue（reka-ui，单元树用 reka-ui 的 Tree，成员选择用 Command）、Tailwind CSS 4、tailwind-scrollbar、vue-i18n 11、vue-sonner、VueUse、Unovis（通过 shadcn-vue 的 chart 组件）、d3-array（图表纵轴的刻度）、Lucide。

## 代码结构

遵循仓库的[路由约定](../../AGENTS.md#路由约定)：

```
index.html
vite.config.ts               插件：Tailwind、TanStack Router（文件路由、自动分包）、Vue；生成的 zod 模型按纯函数做摇树；开发服务器把 /api 代理到 api
src/
├── main.ts                  创建应用：i18n、QueryClient（接口错误按错误码提示，401 回登录页）、路由上下文，挂载
├── router.ts                创建路由，注册路由和 staticData 的类型（区域、页面、所需权限）
├── styles.css               Tailwind、主题、全局滚动条（细、悬停时显示）
├── routeTree.gen.ts         路由树，由 TanStack Router 插件生成
├── components/              跨区域的应用组件：Logo、时间范围 Range、个人报表 Usage 和最近会话 Sessions、令牌状态 TokenState、插件状态 Status、
│                            加载失败 Failure、API key 列表 Keys 和新建 KeyDialog、审计的筛选和表格 Audits（组织审计和系统审计共用）、
│                            范围选择 ScopePicker（组织、单元、项目、汇报线）、本人才能做的操作 Personal（模拟成员时置灰并说明原因）、
│                            系统管理员选择要模拟的成员 ImpersonateDialog
├── composables/             useRegistry（注册表：权限、角色、开关、标签的显示名和开关的定义）、useNames（单元、项目、范围的显示名和路径）、
│                            usePage（页面标题）、useSignOut（退出登录）、useOrganization（进入、切换、离开组织）、
│                            useImpersonation（打开成员选择）、useIdentity（当前身份的姓名、邮箱、首字母，是否正在模拟）、
│                            useFigures（指标的名称、口径、格式、变化和走势线）、useModels（模型的颜色、堆叠面积和费用排行）、
│                            useHours（星期 × 钟点热力图的数据和标签）、useDays（时间范围里每天的标题）、
│                            usePlugin（本人的令牌、插件的上报状态、版本是否低于最低版本）
├── utils/                   session（路由守卫取 /api/me 和 /api/me/permissions，401 时去登录页）、permits（页面所需区域和权限的判断）、
│                            branches（单元树的下拉选项）、zones（时区选项）
└── routes/
    ├── __root.*             根路由：浏览器标题、通知、开发工具、界面语言、出错页、404
    ├── login.*              登录：“用 OIDC 登录”按钮、系统管理员的密码表单、登录失败的原因
    ├── organizations.*      成员属于多个组织时选一个进入
    ├── pending.*            未开通
    ├── _shell.*             应用外壳：取 /api/me，没登录、未开通、没选组织、无权访问时跳转；区域栏、菜单、顶栏、命令面板；
    │                        系统管理员模拟成员时的横幅（切换成员、停止模拟）和成员选择对话框
    └── _shell/
        ├── -components/     外壳组件：Rail（区域、通知）、Navigation（菜单、数量、插件状态）、Topbar（组织切换、账号菜单）、Palette；
        │                    菜单定义和按权限过滤 menu.ts，通知来源 notices.ts（未读周报、当天新的沉默、待处理的删除申请）
        ├── index.ts         根路径：在组织里跳到 /me，不在组织里的系统管理员跳到 /system，成员跳到组织选择
        ├── me/              我的：报表、插件（上报状态、绑定步骤、令牌、上传说明、删除申请）、API key、周报（收到的、我分享的）；
        │                    -components 里是绑定步骤 Binding（没绑定时在页面上，已绑定时在对话框里）
        ├── org/             管理层：总览、按成员、个人只读报表、按单元（逐级查看）、按项目（费用和预算）、名单，都按地址里的范围和项目筛选；
        │                    -components 里是范围选择 Scope、项目筛选 Project、导出 Export
        ├── admin/           管理后台：单元树和详情、项目和详情、成员（编辑、导入）、用户组、角色和权限矩阵、授权、开关、审计、
        │                    API key、SCIM、令牌、删除申请、对话、沉默名单；-components 里是各页的对话框、授权列表 Bindings、
        │                    权限矩阵 Matrix、按注册表生成的开关表单 Settings 和输入 SettingField、授权主体 Principal 和 PrincipalPicker；
        │                    units/-components 里是详情的操作和五个标签页（成员、授权、开关、下级、项目）以及按单元汇总用量的 rollup；
        │                    projects/-components 里是归属规则 Rules
        └── system/          系统：组织（进入时选择要模拟的成员，新建时可以填第一位组织管理员）、API key、价格、系统审计
```

页面在 `staticData` 里声明区域（`area`）和所需权限（`access`，注册表里的权限，可以带锚点范围）。外壳按 `GET /api/me` 和 `GET /api/me/permissions` 判断：系统区域只给不在组织里的系统管理员，其他区域要有当前组织，再按权限过滤菜单，规则见[展示层.md](../../docs/layers/展示层.md#导航)；直接打开看不到的页面时回到首页。“周报”菜单只在收到或分享过周报时出现。

系统管理员进入组织时先在 ImpersonateDialog 里选一名在职成员（组织管理员排在前面并默认选中），之后外壳、菜单和页面都按这名成员显示，顶部多一条橙色横幅；横幅、组织切换器、成员页和个人只读报表的“以他的身份查看”都打开同一个对话框。生成安装码、新建或吊销个人 API key、吊销令牌、撤回分享的周报、提交删除申请在模拟期间置灰，见[展示层.md](../../docs/layers/展示层.md#模拟成员)。

## 数据

- **请求**：页面只用 `@tandem/queries/api` 里生成的 TanStack Vue Query 钩子和请求函数，参数和返回值的类型、表单的校验规则都取 `@tandem/models/api` 里生成的 zod 模型；路由的 search 参数是 `@tandem/models` 里手写的 zod 模型，枚举和默认值取自生成的参数模型。
- **路径参数**：生成的请求函数不编码路径参数，单元的 slug 路径、邮箱和会话 ID 由调用方用 `encodeURIComponent` 编码（api 要求 `/` 写成 `%2F`）。
- **权限**：菜单和按钮按 `/api/me/permissions` 近似判断（`@tandem/common` 的 `holds`：组织范围覆盖一切，单元范围覆盖子树），只为了不显示用不了的东西，结果以 api 为准。
- **缓存**：查询 30 秒内不重新请求；任何修改成功后让全部查询失效，页面上的数据随之刷新；切换组织或被模拟的成员后清空缓存，按新的权限重新判断当前页面。对话和思考过程每次读取都记入审计，取到后不再因为切回窗口而重新请求。查询第一次失败时提示写在页面上，已有数据时刷新失败才弹出提示；修改失败一律弹出提示，登录表单这类自己显示错误的除外。
- **范围**：管理层页面的 `?scope=` 为空时请求不带这个参数，由 api 取默认的范围，选择框显示返回的范围。
- **导出**：导出用变更调用 `GET /api/org/export`，拿到 CSV 后在浏览器里存成 `tandem-<表>-<日期>.csv`（加 BOM，Excel 直接打开不乱码）；失败时按错误码提示。
- **分页**：表格在浏览器里每页 50 行；最近会话和审计记录按 api 的分页取，每页 50 个会话天或 50 条，api 返回总数。分页条都是 components 的 Pager（基于 shadcn-vue 的 Pagination）。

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

- 开发服务器把 `/api` 代理到 `http://localhost:3000`，先按 [apps/api](../api/README.md) 在 3000 端口启动 api，并把它的 `BASE_URL` 设为 `http://localhost:5173`，登录回调和一次性登录链接才会回到开发服务器。
- 部署时不单独运行：api 的镜像在构建时执行 `pnpm build`，把 `dist` 放进镜像，由 api 提供，不是接口也不是文件的路径回落到 `index.html`。
- 页面代码按路由分包，入口只含路由定义、search 参数的校验和 `/api/me` 的守卫。生成的请求代码按契约的 tag 分文件（`queries/api/<tag>/<tag>.ts`，由生成的 `index.ts` 汇总导出），入口只带守卫用到的 `me`，其余打进用到它们的分包；生成的 zod 模型按纯函数摇树，入口里只有 search 参数用到的几个。

## 开发

- 开发服务器右下角是 TanStack Router 的开发工具，生产构建里不包含。
- shadcn-vue 的组件用它的命令行加到 `packages/shadcn`（在那个目录运行 `pnpm dlx shadcn-vue@2.9.0 add <组件>`，已有的文件不覆盖）。生成后改过的地方：主题 `theme.css`、按钮的默认样式、提示的 warning 样式、确认按钮 AlertDialogAction 的 variant、图表提示 ChartTooltipContent（数值为 0 时也显示，名称和数值之间留出间距）。
