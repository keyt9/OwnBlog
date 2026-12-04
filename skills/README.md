# skills/ — 项目级 AI 编码技能包（单一真源）

本目录是 OwnBlog 项目**唯一**的 skill 真源。各 AI 宿主通过项目级软链指向这里，不复制第二份文件，避免版本漂移。

## 来源与版本

| 包 | 上游 | 集成 commit | 许可证 | 本目录内容 |
| --- | --- | --- | --- | --- |
| oil-ui | https://github.com/oil-oil/oil-ui | `2bd22bc6ea1b677fbf335c394ac4363bcdb8caf2` (v0.34.11) | MIT | `oil-ui/`（SKILL.md + references/ + scripts/ + assets/） |
| oil-motion-effect | 同上（仓库内 `skills/`，开源版附赠） | 同 oil-ui | MIT | `oil-motion-effect/` 全量 |
| GSAP 官方 skills | https://github.com/greensock/gsap-skills | `aed9cfd3277740755f6bfc1155c7aa645403b760` | MIT | `gsap-*/` 共 8 个 + `llms.txt` 索引 |
| amap-jsapi-skill | https://github.com/AMap-Web/amap-skills/tree/main/amap-jsapi-skill | `0e544c2c46846d9e5b726efe9e78fe87252b7e29` (v1.1.0) | MIT（SKILL.md 声明） | `amap-jsapi-skill/`（SKILL.md + references/ + README_zh.md） |
| gorm-expert | https://github.com/LeoYeAI/openclaw-master-skills/tree/main/skills/gorm-expert-skill | `16df02a4fd2916ebd862a1a151521245a2b64153` (v1.6.0) | MIT | `gorm-expert/` 全量 35 文件（SKILL.md + 18 篇 references/ + 8 个 scripts/ + assets/dbcore/） |

剔除的无关内容：oil-ui 的 `tests/`、`.github/`、多语言 README、`assets/readme/` 配图；amap 的 `resource/` 演示截图（约 19MB）；GSAP 的 `examples/`、`.claude-plugin/`、`.cursor-plugin/`、`.github/`。**所有 SKILL.md 引用的 `references/` `scripts/` `assets/` 均完整保留**，保证 skill 可独立工作。

**对上游唯一的合规改写**：`amap-jsapi-skill/references/api/services-other.md` 第 100 行原有一条带真实可用 `key=d9fba2f…` 的示例 URL，已替换为「到高德开放平台自行申请 + 环境变量注入」的占位说明。上游其余内容保持原样。任何 agent 都不应把 Key 硬编码进本项目代码。

许可证原文：`LICENSES/oil-ui-MIT.txt`、`LICENSES/gsap-skills-MIT.txt`、`LICENSES/amap-jsapi-skill-MIT.md`（补录说明）、`LICENSES/gorm-expert-MIT.txt`。

**gorm-expert 的目录名说明**：上游目录叫 `gorm-expert-skill`，但 SKILL.md 的 frontmatter `name: gorm-expert`。本项目约定「目录名 == frontmatter name」（各宿主按 name 解析），因此本地目录统一为 `gorm-expert`，**未改动 SKILL.md 任何内容**。

## 清单（12 个 SKILL.md）

| Skill | 用途 | 触发场景 |
| --- | --- | --- |
| `oil-ui` | UI/UX 设计全流程：设计方向探索、三方向对比页、DESIGN.md 冲突排查、真实截图评审 | 做新页面 / 改版 / 视觉评审 / "页面不好看" |
| `oil-motion-effect` | 界面动效手感：按压反馈、状态切换、转场、滚动编排、动效体检 | "动画廉价/卡顿"、"加转场"、"提升手感" |
| `gsap-core` | gsap.to/from/fromTo、ease、stagger、defaults、matchMedia 降级 | 写任何 GSAP 补间动画 |
| `gsap-timeline` | 时间线编排、position 参数、label、嵌套、播放控制 | 多步动画序列 |
| `gsap-scrolltrigger` | 滚动联动、pin、scrub、refresh、清理 | 视差、滚动触发、阅读进度条 |
| `gsap-plugins` | ScrollTo / Flip / Draggable / SplitText / DrawSVG / CustomEase 等 | 用到具体插件；所有插件现已免费 |
| `gsap-utils` | clamp / mapRange / interpolate / snap / toArray 等 | 数值映射与工具方法 |
| `gsap-react` | useGSAP、ref、context、SSR 清理 | React 项目（本项目参考其清理思路） |
| `gsap-frameworks` | Vue/Svelte 生命周期、作用域选择器、卸载清理 | **本项目 Vue 3 写动效时优先读这个** |
| `gsap-performance` | transform 优先、will-change、批处理、60fps | 动效卡顿、性能优化 |
| `amap-jsapi-skill` | 高德 JSAPI v2.0：生命周期、安全配置、3D 视图、覆盖物、图层、LBS 服务 | 足迹地图、marker、图层、地理编码 |
| `gorm-expert` | GORM v2 最佳实践与性能优化：代码审查（R1–R27）、N+1、连接池、事务、Clause/Upsert、Session 安全、索引、软删、缓存、分库分表、可观测性 | 写/审 `backend/models/`、慢查询、加索引、写 struct、连接池调优、事务、迁移 |

`gorm-expert` 自带 8 个 Python 脚本（**仅标准库，无网络无 subprocess，已实测可跑**）：

| 场景 | 脚本 |
| --- | --- |
| Go 代码审查 | `scripts/analyze_gorm.py`（R1–R27，CI 可 `--format json`） |
| CREATE TABLE → struct | `scripts/gen_model.py`（PG 加 `--dialect pg`） |
| 连接池计算 | `scripts/pool_advisor.py --qps --avg-latency-ms --app-instances` |
| SQL 性能分析 | `scripts/query_explain.py "SELECT ..."` |
| 迁移 SQL 生成 | `scripts/migration_gen.py old.go new.go --table users` |
| Scope 生成 | `scripts/scope_gen.py model.go --tenant --paginate` |
| Benchmark 模板 | `scripts/bench_template.py` |
| 项目初始化 | `scripts/init_project.py --output ./dir --dry-run`（**本项目不用，见下方约定 7**） |

`llms.txt` 是 GSAP 官方索引，含每个 skill 的完整触发词表，不确定用哪个 GSAP skill 时先读它。

## 宿主入口

| 宿主 | 项目级目录 | 指向 |
| --- | --- | --- |
| Claude Code | `.claude/skills` | → `../skills` |
| Codex / 通用 AGENTS.md | `.codex/skills` | → `../skills` |
| Cursor | `.cursor/skills` | → `../skills` |
| WorkBuddy | `.workbuddy/skills` | → `../skills` |

软链用相对路径 `../skills`，提交到 git 后 clone 下来即可用（macOS / Linux 原生支持；Windows 需开启开发者模式或改用目录联接）。若某宿主不跟随软链，直接把该宿主的 `skills/` 目录替换成真源拷贝即可，但注意之后要同步更新。

## 本项目使用约定（务必先读）

1. **动效实现以项目规范为准**：本项目 `docs/动效清单与落地.md` 规定全站用 GSAP 3.15，**禁用 ScrollSmoother**（与 sticky Header / 详情页 TOC 冲突）。`gsap-plugins` 里若推荐 ScrollSmoother，以项目规范否决它。
2. **Vue 生命周期**：用 `gsap.context()` 包裹，`onUnmounted` 里 `ctx.revert()`；降级用 `gsap.matchMedia()` 而非自写 matchMedia。
3. **样式**：Tailwind 4 + Ant Design Vue 全量注册；禁止 `!important`、禁止用 Tailwind 覆盖 AntD 组件样式（token 走 `ConfigProvider.theme`）。oil-ui 只负责设计判断，不负责改业务代码。
4. **地图合规红线（强制）**：只允许高德 / 腾讯 / 百度 / 天地图；禁止 Google Maps、Apple Maps、Bing 海外版、Mapbox、Leaflet+OSM 等境外图源。本项目已定高德 JSAPI 2.0。**任何代码不得内嵌可用的真实 Key**，必须写占位符并提示使用者到高德开放平台自行申请；生产环境 `securityJsCode` 必须走后端代理 `serviceHost`，不得在前端明文暴露。
5. **足迹数据合规**：坐标只到城市中心点，后台手动录点，不采集访客 IP 归属地，不公开他人位置数据，支持「延迟显示」与「一键隐藏当前」。
6. **依赖状态**：前端 `package.json` 目前**尚未安装** `gsap` 与 `@amap/amap-jsapi-loader`。真正实现动效/地图前需先 `pnpm add gsap @amap/amap-jsapi-loader`，并注意 GSAP 不进首屏关键路径（动态 `import()`）。
7. **gorm-expert 与本项目架构有 4 处冲突，一律以项目规范为准**（skill 只提供方法论，不改项目结构）：

| # | skill 的建议 | 本项目现状 | 裁决 |
| --- | --- | --- | --- |
| 1 | **核心原则 #1：禁止物理外键，必须逻辑外键**，`gorm.Config` 必须设 `DisableForeignKeyConstraintWhenMigrating: true` | `backend/migrations/schema.sql` 有 **20 处 `REFERENCES` 物理外键**（`ON DELETE CASCADE` 等），且建表走 SQL 不走 AutoMigrate | ⚠️ **待你拍板**。项目目前是「数据库层强约束」路线，与 skill 相反。**在你就此做出决定前，不要按 skill 去删外键或改 schema** |
| 2 | 提供 `assets/dbcore/` 脚手架（BaseModel、QueryBuilder、Snowflake ID、事务封装），建议 `init_project.py --output ./internal/dbcore` | 项目是 **gin MVC 扁平目录**，**明令禁止 `internal/`**，也没有 `service/ repository/` | **否决 dbcore 脚手架**。项目结构已定，不引入第二套数据访问层 |
| 3 | 示例大量基于 **MySQL**（`mysql.Open`、dbresolver 读写分离、sharding 分库分表） | 项目用 **PostgreSQL 19** + `gorm.io/driver/postgres v1.6.0` | 只取通用部分（连接池、Session、Clause、索引、软删）。**MySQL 专属建议（读写分离、分库分表）不适用**；`gen_model.py` 必须加 `--dialect pg` |
| 4 | 建议 `SkipDefaultTransaction: true` + `PrepareStmt: true` | `backend/models/init.go` 当前**两者都没开** | 🟡 可选优化，非强制。改动前需评估：项目有事务写法（`post_admin.go` 的 `Replace` tags），开 `SkipDefaultTransaction` 前先确认没有隐式依赖默认事务 |

**gorm-expert 的正确用法**：把它当**审查与调优工具**，不是架构模板。典型场景——写完 `backend/models/*.go` 后跑 `analyze_gorm.py` 自查；上线前用 `pool_advisor.py` 算连接池（当前 `config.yaml` 是 `max_open_conns: 20 / max_idle_conns: 10`）；加索引前读 `references/indexing.md`。**它推荐的目录结构、脚手架、MySQL 方案一律不采纳。**

### 已跑过一次全量审查（2026-12-04），结论如下

对 `backend/models/*.go` + `backend/controllers/*.go` 跑 `analyze_gorm.py`，共 8 条告警。**逐条核实后，4 条是误报或不适用，不要去"修"**：

| 告警 | 核实结论 |
| --- | --- |
| 🔴 `WHERE_SQL_INJECTION`（`post.go` 的 `title ILIKE ?`） | **误报**。代码用 `?` 占位符参数绑定，拼进字符串的只是 `%` 通配符，参数不会进 SQL 文本。**不要改成"更安全"的写法** |
| 🟡 `AUTO_MIGRATE_IN_BUSINESS` | **不适用**。项目建表走 `migrations/schema.sql`；`models/init.go` 里的 AutoMigrate 只在 `IsProd()==false` 时跑，且失败只 Warn 不阻塞（注释已写明） |
| 🟡 `FK_MIGRATION_NOT_DISABLED` | **不适用**。项目不用 AutoMigrate 建表，物理外键是 `schema.sql` 里手写的，与 GORM 配置无关。是否去外键见上表冲突 #1，待用户拍板 |
| 🟡 `SELECT_STAR`（`First(&c, id)`） | **可接受**。按主键查单行，字段数不多，不值得为此写 `Select` 列表 |
| 🟡 `MISSING_PREPARE_STMT` / `MISSING_SKIP_DEFAULT_TX` | **可选优化**，见上表冲突 #4 |
| 🟡 `DYNAMIC_OFFSET` | **已知取舍**。当前数据量下 OFFSET 分页没问题；若文章量到万级再改游标分页 |
| 🔵 `SOFT_DELETE_REMINDER` | 提示性，无需动作 |

## 更新方式

```bash
# 在临时目录重新 clone 后，对比 commit；只覆盖对应 skill 目录
cd /tmp && git clone --depth 1 https://github.com/oil-oil/oil-ui.git oil-ui-new
# 确认差异后 rsync 到 skills/<对应目录>，并更新本文件的 commit 表
```

不要直接把上游仓库整个拷进项目，也不要让多个宿主目录各存一份拷贝。
