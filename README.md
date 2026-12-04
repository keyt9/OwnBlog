# OwnBlog

一个个人博客 + 个人展示站。Go（Gin + GORM）+ Vue3（TS + Vite）。

- 设计文档：`docs/`（架构总纲、后端/前端规范、功能清单、页面设计、视觉与动效）
- 后端：`backend/`（gin 传统 MVC：`config / controllers / global / middlewares / models / router / utils`）
- 建表：`backend/migrations/schema.sql` + `seed.sql`（28 张表，幂等可重跑）
- 前端：`frontend/`

## 本地跑起来

### 1. 一条命令起全部依赖 + 后端

```bash
docker compose -f deploy/docker-compose.yml up -d --build
```

会起三个容器（同一 compose 工程，不是塞进一个容器）：

| 容器 | 作用 | 宿主端口 |
| --- | --- | --- |
| `ownblog-postgres-1` | PostgreSQL 19，首次启动自动执行 `schema.sql` + `seed.sql` | `127.0.0.1:5432` |
| `ownblog-redis-1` | Redis 8 | `127.0.0.1:6379` |
| `ownblog-api-1` | Go 后端（镜像由 `backend/Dockerfile` 构建） | `127.0.0.1:8081` → 容器 8080 |

**为什么是 8081**：宿主 8080 被 NetyAdmin 占用。容器内仍是 8080，改映射即可。

常用命令：

```bash
docker compose -f deploy/docker-compose.yml ps        # 看状态
docker compose -f deploy/docker-compose.yml logs -f api
docker compose -f deploy/docker-compose.yml down      # 停掉（保留数据卷）
docker compose -f deploy/docker-compose.yml down -v   # 连数据一起删，下次重建会重新执行 SQL
```

管理员账号由后端启动时创建：`admin / admin123456`（可用 `OWNBLOG_ADMIN_USER` / `OWNBLOG_ADMIN_PASSWORD` 覆盖）。

> 想在本机直接跑后端（不走容器）：`cd backend && OWNBLOG_APP_PORT=18080 go run .`

### 2. 前端（:5173）

```bash
cd frontend && pnpm install && pnpm dev
```

前端把 `/api` 代理到后端。默认目标是 `127.0.0.1:8080`，用 compose 起的后端在 8081，所以：

```bash
VITE_API_TARGET=http://127.0.0.1:8081 pnpm dev
```

## 检查

```bash
cd backend && go build ./... && go test ./...
cd frontend && pnpm build     # vue-tsc --noEmit && vite build
```

## AI 协作

- `AGENTS.md` — 所有 AI 编码代理的项目约束（接口全 POST、gin MVC 扁平目录、Tailwind 4 + AntDV、GSAP 动效、地图合规红线等）。`CLAUDE.md` 导入它，`agent.md` 是指向它的兼容软链。
- `skills/` — 项目级 AI 技能包真源（11 个 `SKILL.md`）：`oil-ui`、`oil-motion-effect`、8 个 GSAP 官方 skill、高德 `amap-jsapi-skill`。来源、版本、许可证与更新方式见 `skills/README.md`。
- `.claude/skills`、`.codex/skills`、`.cursor/skills`、`.workbuddy/skills` 均软链到 `skills/`，各宿主打开本仓库即可发现，不重复存文件。
