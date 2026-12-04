# 数据库脚本

两个文件，按字母序执行即可（`schema` 在 `seed` 前）。

| 文件 | 内容 |
| --- | --- |
| `schema.sql` | 28 张表 + 索引 + 注释，全部 `IF NOT EXISTS` |
| `seed.sql` | 3 角色 / 14 权限点 / 角色权限映射 / 5 技能分类 / 4 站点配置 / 1 示例文章 |

## 怎么执行

```bash
psql "postgres://ownblog:dev123456@localhost:5432/ownblog_dev?sslmode=disable" \
  -v ON_ERROR_STOP=1 -f backend/migrations/schema.sql

psql "postgres://ownblog:dev123456@localhost:5432/ownblog_dev?sslmode=disable" \
  -v ON_ERROR_STOP=1 -f backend/migrations/seed.sql
```

`-v ON_ERROR_STOP=1` 必须带，否则中间报错会继续往下跑，最后看起来"成功"但少了一半表。

## 用 Docker 临时起一个库

```bash
docker run -d --name ownblog-pg \
  -e POSTGRES_USER=ownblog -e POSTGRES_PASSWORD=dev123456 -e POSTGRES_DB=ownblog_dev \
  -p 5432:5432 postgres:19-alpine

docker exec -i ownblog-pg psql -U ownblog -d ownblog_dev -v ON_ERROR_STOP=1 \
  < backend/migrations/schema.sql

docker exec -i ownblog-pg psql -U ownblog -d ownblog_dev -v ON_ERROR_STOP=1 \
  < backend/migrations/seed.sql
```

也可以把整个目录挂到 `/docker-entrypoint-initdb.d/`，容器首次启动会按文件名自动执行（`schema.sql` → `seed.sql`，字母序刚好正确）。

## 规矩

1. **改表 = 加新文件**，不要改已执行过的 `schema.sql`（别人的库会对不上）。增量文件命名 `alter_xxx.sql`。
2. 不加物理外键拼接的复杂逻辑，但**列上的 `REFERENCES` 保留**，让数据库兜底。
3. 索引名格式 `idx_{表}_{用途}`，唯一索引 `uk_{表}_{字段}`。
4. `footprints` 有两条特殊索引，别删：
   - `uk_footprints_city` —— 同城多次到访合并成一行
   - `uk_footprints_current ... WHERE is_current` —— 保证「当前所在」全局只有一个
5. 管理员账号**不在 SQL 里**：密码要 bcrypt，由 `models.SeedBaseData()` 启动时幂等创建。
6. 示例文章 `hello-world` 上线前删掉。
