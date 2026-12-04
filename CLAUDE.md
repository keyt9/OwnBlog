# CLAUDE.md — OwnBlog（Claude Code 入口）

@AGENTS.md

> 上面这行导入 `AGENTS.md` 全文，它是本项目约束的唯一权威来源，避免在两份文件里各写一份导致漂移。
> 若当前工具未展开 `@` 导入，请**先手动读 `AGENTS.md` 再动手**；下面是关键红线的兜底摘要，不替代全文。

---

## 关键红线（摘要，完整版见 AGENTS.md）

1. **接口全部 `POST`**，参数全在 JSON body，不放 URL/query/路径变量；结果语义只用 HTTP 状态码，错误统一 RFC 9457 `problem+json`；**禁止业务码包装**；写操作幂等键由前端 request 层自动补。
2. **后端必须是 gin 传统 MVC 扁平结构**（`config/controllers/global/middlewares/models/router/utils + main.go`），禁止 `internal/ cmd/ service/ repository/`；业务代码不许出现 `*minio.Client`；SQL 只在幂等的 `migrations/schema.sql` + `seed.sql`。
3. **前端 = TailwindCSS 4 + Ant Design Vue**：`@theme` 写在 CSS 里、不导 preflight、没有 `tailwind.config.ts`；组件一律 `a-*`；禁止 `!important` 和用 Tailwind 覆盖 AntD 样式；主题 token 只在 `ConfigProvider` 改。文章全屏预览是自封装 Teleport 层，**不要用 AntD modal/drawer**。后台无顶部导航栏。
4. **图片**：MinIO、仅 `jpg/jpeg/png`、上传前前端压缩、全站 `<LazyImage>` 懒加载。
5. **动效用 GSAP 3.15**：`gsap.context()` + `ctx.revert()`、降级用 `gsap.matchMedia()`、只动 transform/opacity。**禁用 `ScrollSmoother`**（与 sticky Header/TOC 冲突）。中文 SplitText 只拆 lines/words。GSAP 动态 import，不进首屏。
6. **地图合规（强制）**：只允许腾讯/高德/百度/天地图，本项目用高德 JS API 2.0；**禁止 Google/Apple/Bing 海外版/Mapbox/Leaflet+OSM**。**代码里禁止内嵌任何可用的真实 Key 或 securityJsCode**，一律写占位符并提示使用者到 `https://console.amap.com/` 自行申请；生产环境 `securityJsCode` 必须走后端代理 `serviceHost`；配置域名白名单、dev/test/prod 三个不同 Key；坐标系 GCJ-02、容器固定高度、只用官方文档 API；足迹只存城市中心点、不采集访客位置、支持延迟显示与一键隐藏。

---

## Claude Code 专属补充

### 技能发现路径

项目级 skill 真源在 `skills/`（11 个 `SKILL.md`），`.claude/skills` 是指向它的软链。清单与来源见 `skills/README.md`，GSAP 触发词索引见 `skills/llms.txt`。

| 场景 | skill |
| --- | --- |
| 新页面 / 改版 / 视觉方向 / 截图评审 | `oil-ui` |
| 动效手感、转场、动效体检 | `oil-motion-effect` |
| GSAP 补间 / 时间线 / 滚动触发 / 插件 / 性能 | `gsap-core`、`gsap-timeline`、`gsap-scrolltrigger`、`gsap-plugins`、`gsap-performance` |
| **Vue 3 里写 GSAP**（本项目主场景） | `gsap-frameworks` |
| 足迹地图 / marker / 图层 / 地理编码 | `amap-jsapi-skill` |

裁决顺序：`AGENTS.md` 与 `docs/` > skill 通用建议 > 模型默认偏好。例如 skill 推荐 `ScrollSmoother` 时按红线否决。

### 依赖状态

`frontend/package.json` **尚未安装** `gsap` 与 `@amap/amap-jsapi-loader`。真正实现动效/地图前先 `pnpm add gsap @amap/amap-jsapi-loader`，不要凭空写 import 然后声称已完成。

### 验证命令

```bash
cd frontend && pnpm build                    # vue-tsc --noEmit && vite build
cd backend  && go build ./... && go test ./...
docker compose -f deploy/docker-compose.yml up -d --build
VITE_API_TARGET=http://127.0.0.1:8081 pnpm dev
```

前端 5173（Vite 8 绑 IPv6 `[::1]`，用 `localhost` 访问）；后端容器内 8080、宿主 8081。
