# AGENTS.md — OwnBlog 项目指令

> 适用对象：所有在本仓库工作的 AI 编码代理（Claude Code / Codex / Cursor / WorkBuddy / Copilot / Gemini 等）。
> 本文件是**项目约束的唯一权威来源**，`CLAUDE.md` 通过 `@AGENTS.md` 导入本文件。
> 详细设计见 `docs/`（本地草稿，未被 git 收录）；本文件只写"必须遵守"和"去哪查"。

---

## 1. 项目是什么

个人博客 + 个人展示站，前后端分离单仓（monorepo）：

| 层 | 目录 | 技术栈（**版本已锁定，不要擅自升级**） |
| --- | --- | --- |
| 后端 | `backend/` | Go 1.27.2（`go 1.27.0` + `toolchain go1.27.2`）、Gin 1.12、GORM 1.31、PostgreSQL 19、Redis 8、MinIO、JWT、bcrypt、Viper、zap、goldmark |
| 前端 | `frontend/` | Vue 3.5、TypeScript 6.0.3、Vite 8.4.1、vue-tsc 3.3.14、**TailwindCSS 4.3.5**、Ant Design Vue 4.2、Pinia、vue-router 5、axios、markdown-it |
| 动效 | `frontend/` | GSAP 3.15.1（全部插件已免费）——**前端依赖尚未安装，见 §4** |
| 地图 | `frontend/` | 高德地图 JS API 2.0 + `@amap/amap-jsapi-loader`——**前端依赖尚未安装，见 §4** |
| 部署 | `deploy/` | Docker Compose（仅后端与依赖），**前端不容器化** |
| 设计文档 | `docs/` | 架构总纲、前后端规范、功能清单、页面设计、视觉与动效 |

---

## 2. 不可协商的红线

### 2.1 接口：全部 POST + JSON body

- **所有接口一律 `POST`**，路径形如 `POST /api/v1/{资源}/{动作}`。
- **所有参数放 JSON body**，禁止 query string、路径变量、URL 拼接参数。
- 唯一允许的 GET 例外：`/healthz`、`/readyz`、`/metrics`、`/files/{key}`、`/rss.xml`、`/sitemap.xml`、SSG 预渲染 HTML、`OPTIONS` 预检。
- 结果语义**只由 HTTP 状态码表达**；**状态码与错误文案由各 handler 直写**，用标准库 `net/http` 常量 + `c.JSON(http.StatusXXX, gin.H{"error": ...})`。
- **禁止** `{code, message, data}` 业务码包装、`c.JSON(200, gin.H{"code":0})` 这类写法。
- **禁止**把状态码和错误信息收口到 `utils` 统一封装（旧版 `utils.OK/Fail/FailDetail` + RFC 9457 `problem+json` 已于 2026-12-05 裁决拆除，见 `docs/架构改造任务清单.md` §1.8 / H 批）。每个接口的错误信息本来就不一致，按接口语义自己写。
- 唯一保留的安全底线：500 错误只写通用文案，不吐 `err.Error()`，避免泄露表名和 SQL。
- 写操作（`/create` `/update` `/delete` `/like` 等）由 `frontend/src/utils/request.ts` 自动补 `Idempotency-Key`，业务代码不要重复处理；首次 201、重复 200。

### 2.2 后端目录：传统 gin MVC 扁平结构

```
backend/
  config/  controllers/  global/  middlewares/  models/  router/  utils/
  migrations/  main.go  config.yaml  Dockerfile  go.mod
```

- **禁止**引入 `internal/`、`cmd/`、`service/`、`repository/` 分层。
- 业务代码里**不得出现 `*minio.Client`**，必须走 `Storage` 接口（`Put/Delete/PresignGet`）。
- SQL 只在 `backend/migrations/schema.sql`（28 表 + 17 索引）、`seed.sql`、`README.md`；**纯英文命名、无数字前缀、幂等可重跑**；不用 AutoMigrate、不引迁移框架。
- 表结构统一走 `models/base.go`：有自增主键的实体嵌 `BaseModel`（id / 时间戳 / 软删 / 三个审计操作人 `created_by/updated_by/deleted_by`），无 id 的表嵌 `AuditFields`；`schema.sql` 末尾的**幂等 `DO` 块 + `ADD COLUMN IF NOT EXISTS`** 给 28 张表补齐审计与软删列，业务唯一键改成排除软删行的部分唯一索引。
- **删除一律软删**（写 `deleted_at` + `deleted_by`），业务代码**禁止 `Unscoped()` 硬删**；删除类 handler 用 `utils.AuditLog(c, ...)` 往 `audit_logs` 记操作人/时间/IP/UA。`Updates(map)` 不触发模型 hook，需在 map 里显式写 `updated_by`。

### 2.3 前端样式：Tailwind 4 + AntDV

- Tailwind 4 配置写在 `frontend/src/styles/main.css` 的 `@theme`，**没有 `tailwind.config.ts`**；导入 `@import 'tailwindcss/theme.css' layer(theme)` 与 `utilities.css`，**不导 preflight**（会重置 AntD 按钮/标题）。
- 组件**一律用 Ant Design Vue**（`a-*`），**按需引入**：`vite.config.ts` 里用 `unplugin-vue-components` + `AntDesignVueResolver({ importStyle: false })` 自动解析模板中的 `a-*`（AntD v4 用 CSS-in-JS 运行时注入样式，不需要再引组件 CSS）；**已不再 `app.use(Antd)` 全量注册**。命令式 API（`message` / `Modal` / `notification`）在哪用就在哪从 `ant-design-vue` 显式 `import`。主题 token 只在 `App.vue` 的 `ConfigProvider` 改一次。
- 布局与间距走 Tailwind 工具类；`<style scoped>` 仅在 Tailwind 表达不了时保留（如后台渲染的富文本 `.article-body`）。
- **禁止** `!important`、`!m-0` 这类 v3 前缀写法（v4 是后缀 `m-0!`，但本项目干脆不用）、禁止用 Tailwind 覆盖 AntD 组件自身样式。
- 特殊组件自行封装，**不要用 AntD 的 modal/drawer 做文章预览**：文章详情是自封装的 `Teleport` 全屏层（`role="dialog"` + `aria-modal` + body 锁滚动 + `#app` inert + Esc 关闭）。
- 后台**无顶部导航栏**，只有 Sider；前台导航三态（未登录=登录/注册，已登录=用户名，有 `post:publish` 才显示后台入口）。
- **目录按功能模块组织**：页面放 `src/views/<feature>/<view>/index.vue`（每个页面一个文件夹），模块专用组件放 `src/views/<feature>/components/<component>/`；`src/components/base/` 只保留跨模块通用件（`lazyImage.vue` / `skeletonBlock.vue` / `cardRail.vue`）。路由用 `@/views/...` 引用。
- **禁止在模块目录下再套一层 `views/`**：`src/modules/<feature>/views/<view>/` 这套结构 2026-12-06 已被废弃，不要改回去。
- **前端命名一律小驼峰 camelCase**（2026-12-06 定稿）：目录、组件目录、常量、路由 `name` 全部小驼峰（`postCard/`、`tokenKey`、`adminPostEdit`）；**禁止** kebab-case 目录名、`UPPER_SNAKE` 常量、kebab 路由 name。例外：TS 类型/interface 用 PascalCase，`App.vue` / `main.ts` / `index.vue` / `*.d.ts` 保持框架约定名；`import` 变量与模板标签仍用 PascalCase（`<PostCard />`）。
- **跳转统一用 `router.push` / `router.replace`（前后端都适用）**：脚本里 `const router = useRouter()`，点击事件调方法（或直接 `@click="router.push(...)"`）；**模板禁止 `<RouterLink>` / `<router-link>`**。跳转逻辑集中在方法里，加权限校验、埋点、二次确认只改一处。可点元素用 `<a>` / `<a-button>` / `<div>` 并补 `cursor-pointer`，键盘可达加 `tabindex="0"` + `@keydown.enter`。
- **命名禁止孤立缩写（前后端通用）**：模块、文件、类型、函数、常量用完整英文单词，不写 `auth` / `uid` / `req` / `msg` / `cfg` 这类单看不知所云的短名。已统一：`auth` → `authentication`（`controllers`/`middlewares`/`utils` 三个 `authentication.go`、前端 `api/authentication.ts` 与 `views/authentication/`）、`UID`/`uid` → `UserID`/`userID`、`*Req`/`*Resp` → `*Request`/`*Response`、`pgerr.go` → `postgres_error.go`、`MustAuth` → `RequireAuthentication`。允许保留公认缩写：`ctx` / `db` / `id` / `api` / `url` / `http` / `json` / `sql` / `jwt` / 循环 `i`；`json:"uid"`、DB 列名、日志字段属契约，不改。
- **三环境**：`.env.development` / `.env.test` / `.env.production`，变量 `VITE_APP_ENV`、`VITE_API_BASE`、`VITE_API_TARGET`、`VITE_USE_MOCK`、`VITE_SOURCEMAP`；`vite.config.ts` 用 `defineConfig(({ mode }) => ...)` + `loadEnv` 按 mode 读取。
- **分包**：Vite 8 已换 Rolldown，必须用 `build.rolldownOptions.output.codeSplitting.groups` 且**每组写 `minSize: 0`**；对象形式 `manualChunks` 会直接构建失败。产物含 `vendor-vue` / `vendor-antd` / `vendor-misc` 三块，并由 `vite-plugin-compression` 预生成 `.gz`。

### 2.4 图片与资源

- 图片存 **MinIO**；只收 `jpg/jpeg/png`；**上传前前端压缩**；全站用 `<LazyImage>`（`width/height` 必传、`loading=lazy`、`decoding=async`、宽高比占位）。
- 别把图片塞进数据库或前端 `public/`。

### 2.5 动效：GSAP 3.15

详细见 `docs/动效清单与落地.md`。要点：

- 全站动效用 GSAP，不手写 rAF / FLIP。
- **禁用 `ScrollSmoother`**：要求 `#smooth-wrapper/#smooth-content` 两层结构，会和吸顶 Header、详情页 TOC 的 `position: sticky` 打架，且属滚动劫持。要顺滑感用原生 `scroll-behavior: smooth` + `ScrollTrigger` 的 `scrub`。
- 用 `gsap.context()` 包裹，`onUnmounted` 里 `ctx.revert()`；降级用 **`gsap.matchMedia()`**（支持 `prefers-reduced-motion`），不要自写 `window.matchMedia` 判断。
- 只动 `transform` / `opacity` / `autoAlpha`；改 `height/top/margin` 一样触发 layout。
- `SplitText` 拆中文只到 `lines`/`words`；逐字入场只给 ≤12 字短标题用。
- GSAP **动态 `import()`**，不进首屏关键路径（core 27KB / +ScrollTrigger 44KB 落在异步 chunk）。
- `ScrollTrigger.refresh()` 在 DOM/布局变化后调用；DOM 移除或路由切换时 kill 对应实例。

### 2.6 地图合规（**强制，集成 amap-jsapi-skill 后尤其适用**）

- **只允许**腾讯地图 / 高德地图 / 百度地图 / 天地图。本项目已定 **高德 JS API 2.0**。
- **禁止** Google Maps、Apple Maps、Bing 海外版、Mapbox、Leaflet + OSM、直连境外 OSM 瓦片等无资质图源。
- **任何代码/文档/示例都不得内嵌、预置或夹带可用的真实 Key 与安全密钥**。Key 一律写成显式占位符，例如：
  `key: '请到高德开放平台 https://console.amap.com/ 申请自己的 Web端(JS API) Key 并替换此占位符'`。
  `securityJsCode` 同理用占位符。需要时提示使用者：控制台 → 应用管理 → 我的应用 → 添加 Key（Web端 JS API）→ 取得 Key 与安全密钥 → 替换占位符。
- 密钥通过环境变量注入（amap skill 声明 `AMAP_JSAPI_KEY`），**不写进源码、不提交 git**。
- 加载地图前必须设置 `window._AMapSecurityConfig`；**开发环境**可明文 `securityJsCode`，**生产环境必须走后端代理 `serviceHost`**，不得在前端明文暴露安全密钥。
- 前端 Key 必然可被嗅探 → 配置 **域名/Referer 白名单**；**dev / test / prod 用三个不同 Key**，避免本地调试烧线上配额；定期轮换、监控配额。
- 坐标系 **GCJ-02**；地图容器必须有**固定高度**（`100vh` 或像素值），flex 布局下尤其容易塌成 0 导致白屏。
- 只用高德官方文档中存在的 API / 属性 / 事件，**不要臆造**；插件按需声明。
- 国界、中国台湾、南海诸岛等领土表达必须符合国家标准；不标注军事禁区、涉密单位、未公开敏感坐标。
- **足迹数据隐私**：只存**城市中心点**（不存 GPS 精确坐标、不显示街道/小区），后台手动录点，**不采集访客 IP 归属地**，不公开他人位置数据；支持「延迟 7 天显示」与「一键隐藏当前」；空态时不渲染地图。

---

## 3. 项目级 AI 技能包（skills/）

`skills/` 是**唯一真源**；`.claude/skills`、`.codex/skills`、`.cursor/skills`、`.workbuddy/skills` 都是指向它的软链。清单与来源见 `skills/README.md`。

| 场景 | 读哪个 skill |
| --- | --- |
| 做新页面 / 改版 / 视觉方向 / 截图评审 | `oil-ui` |
| 动效手感、转场、按压反馈、动效体检 | `oil-motion-effect` |
| 写 GSAP 补间、时间线、ScrollTrigger、插件、性能 | `gsap-core` / `gsap-timeline` / `gsap-scrolltrigger` / `gsap-plugins` / `gsap-performance` |
| **Vue 3 里写 GSAP**（生命周期与清理） | `gsap-frameworks`（辅以 `gsap-react` 的 `context` 思路） |
| 不确定用哪个 GSAP skill | `skills/llms.txt`（**GSAP 官方**触发词索引，非全库索引） |
| 足迹地图、marker、图层、地理编码、LBS 服务 | `amap-jsapi-skill` |
| 写/审 `backend/models/`、慢查询、加索引、写 struct、连接池、事务、迁移 | `gorm-expert`（**只当审查与调优工具**，见下方警告） |

**裁决顺序**：本项目 `AGENTS.md` 与 `docs/` 规范 > skill 通用建议 > 模型自身偏好。
例如 `gsap-plugins` 若推荐 `ScrollSmoother`，按 §2.5 否决；`oil-ui` 只做设计判断，不改业务逻辑与接口。

> ⚠️ **`gorm-expert` 有 4 处与本项目冲突，禁止照搬**（详见 `skills/README.md` 约定 7）：
> 1. 它要求「禁止物理外键」，但本项目 `schema.sql` 有 20 处 `REFERENCES` 物理外键 —— **未经用户拍板不得删改外键**；
> 2. 它的 `assets/dbcore/` 脚手架要求 `internal/` 目录 —— 按 §2.2 **否决**，不引入第二套数据访问层；
> 3. 它大量示例基于 MySQL（读写分离、分库分表）—— 本项目是 PostgreSQL 19，**MySQL 专属建议不适用**，`gen_model.py` 必须加 `--dialect pg`；
> 4. 它建议开 `SkipDefaultTransaction` / `PrepareStmt` —— 属可选优化，改动前先确认 `post_admin.go` 的事务写法不受影响。
>
> 可用的部分：`scripts/analyze_gorm.py` 自查代码、`pool_advisor.py` 算连接池、`references/` 里的索引/Session/Clause/软删方法论。

---

## 4. 常用命令

```bash
# 一条命令起 PostgreSQL 19 + Redis 8 + Go 后端（前端不容器化）
docker compose -f deploy/docker-compose.yml up -d --build
docker compose -f deploy/docker-compose.yml ps
docker compose -f deploy/docker-compose.yml logs -f api
docker compose -f deploy/docker-compose.yml down        # 保留数据卷
docker compose -f deploy/docker-compose.yml down -v     # 连数据一起删，下次重建会重跑 SQL

# 后端本机直跑（宿主 8080 被 NetyAdmin 占用时改端口）
cd backend && OWNBLOG_APP_PORT=18080 go run .
cd backend && go build ./... && go test ./... && go vet ./...

# 前端
cd frontend && pnpm install
pnpm build          # vue-tsc --noEmit && vite build --mode production
pnpm build:test     # 测试环境产物（VITE_APP_ENV=test）
pnpm build:prod     # 生产环境产物（VITE_APP_ENV=production）
VITE_API_TARGET=http://127.0.0.1:8081 pnpm dev  # compose 起的后端在 8081
```

> `pnpm build` 会先跑 `vue-tsc --noEmit`（按需引入后 `src/components.d.ts` 自动生成，AntDV 组件有精确类型，模板回调签名要匹配 `MenuInfo` 等类型）。产物按 `vendor-vue/vendor-antd/vendor-misc` 分包并生成 `.gz`。

**尚未安装、真正动手做动效/地图时才装**（当前 `package.json` 里没有这两个依赖，别凭空 import）：

```bash
cd frontend && pnpm add gsap @amap/amap-jsapi-loader
```

> GSAP 全部插件自 Webflow 收购后免费，`gsap` 公共包即可，不需要 Club 账号 / `.npmrc` / 私有仓库。
> 高德 Key 与 `securityJsCode` 走环境变量（如 `AMAP_JSAPI_KEY`），按 §2.6 用占位符，不写进源码。

**端口与坑**：
- 前端 `5173`；Vite 8 默认绑 **IPv6 `[::1]`**，`curl http://localhost:5173` 通、`127.0.0.1` 不通，排查时别误判成没起来。
- 后端容器内始终 `8080`，宿主映射到 `127.0.0.1:8081`（因 8080 被 NetyAdmin 占）。
- Vite 代理默认目标 `127.0.0.1:8080`，用 compose 时必须 `VITE_API_TARGET=http://127.0.0.1:8081`。
- 管理员初始账号 `admin / admin123456`（可用 `OWNBLOG_ADMIN_USER` / `OWNBLOG_ADMIN_PASSWORD` 覆盖）。
- 健康检查：`GET /healthz`、`GET /readyz`（PG/Redis true，MinIO 视镜像是否可用）。

---

## 5. 工作方式

- 用**中文**沟通；输出简洁、结构化（表格/要点），不堆代码，除非明确要求。
- **架构/规范阶段只写 `docs/`，不提前写 `backend/`、`frontend/` 代码**；阶段顺序由用户决定。
- 改完前端必须跑 `pnpm build`（含 `vue-tsc --noEmit`）；改完后端跑 `go build ./... && go test ./...`。
- 不要擅自升级已锁定的依赖版本（本项目踩过 TS 7 + vue-tsc 不兼容、退回 TS 6.0.3 的坑）。
- 不要启后台常驻服务后不管；用户偏好任务结束即关闭临时进程（已明确提过"后台任务关掉"）。
- 前端**不做容器化**；不要往 compose 里塞前端。
- 未完成/占位项（展示内容录入表单、足迹地图、MinIO 实跑、监控图表）要如实标注为占位，不要谎称已完成。

---

## 6. 文档索引

| 文件 | 内容 |
| --- | --- |
| `docs/架构设计文档.md` | 总纲（v2.4），接口、RBAC、缓存、部署、取舍推演 |
| `docs/后端架构规范.md` | v0.2 全 POST 版；controller/model/状态码/幂等 |
| `docs/前端架构规范.md` | Tailwind 4 + AntDV、目录、断点、GSAP 接入 |
| `docs/开发流程规范.md` | 阶段划分与验收 |
| `docs/前端页面设计.md` | 8 个锚点区、后台页面、文章全屏预览 |
| `docs/动效清单与落地.md` | GSAP 3.15 实现路线与坑表 |
| `docs/视觉风格规范.md` / `docs/功能清单.md` | 视觉 token / 功能与优先级（含足迹地图 4.1 规格） |
| `docs/M0落地说明.md` | M0 已落地范围与检查结果 |
