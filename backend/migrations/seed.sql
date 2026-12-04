-- ============================================================
-- OwnBlog 基础数据
-- 用法：psql ... -f seed.sql（必须排在 schema.sql 之后）
-- 全部 ON CONFLICT DO NOTHING，可重复执行
-- 管理员账号不在本文件：密码要 bcrypt，由 models.SeedBaseData() 启动时创建
-- ============================================================

-- ------------------------------------------------------------
-- 角色
-- ------------------------------------------------------------

INSERT INTO roles (code, name, description, is_system) VALUES
    ('super_admin', '超级管理员', '站长本人，全部权限', true),
    ('editor',      '编辑',       '可写文章、审评论，看不到用户与运维', true),
    ('reader',      '读者',       '只能评论与点赞', true)
ON CONFLICT (code) DO NOTHING;

-- ------------------------------------------------------------
-- 权限点（14 个）
-- ------------------------------------------------------------

INSERT INTO permissions (code, name, group_name, description) VALUES
    ('post:read',        '查看文章',   '内容', '含草稿与归档'),
    ('post:create',      '新建文章',   '内容', ''),
    ('post:update',      '编辑文章',   '内容', '仅限自己名下'),
    ('post:publish',     '发布/下线',  '内容', '控制 status 流转'),
    ('post:delete',      '删除文章',   '内容', '软删进回收站'),
    ('comment:moderate', '审核评论',   '内容', '通过 / 隐藏 / 删除'),
    ('file:upload',      '上传文件',   '内容', ''),
    ('stats:read',       '查看内容统计','数据', 'PV/UV、文章排行'),
    ('ops:read',         '查看系统监控','数据', 'QPS/延迟/错误/资源，只授超管'),
    ('user:manage',      '用户管理',   '系统', '列表 / 改角色 / 禁用'),
    ('role:manage',      '角色权限',   '系统', '维护角色与权限点'),
    ('setting:read',     '查看配置',   '系统', ''),
    ('setting:write',    '修改配置',   '系统', '含监控阈值'),
    ('audit:read',       '查看审计日志','系统', '')
ON CONFLICT (code) DO NOTHING;

-- ------------------------------------------------------------
-- 角色 ↔ 权限
-- ------------------------------------------------------------

-- super_admin：全部
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'super_admin'
ON CONFLICT DO NOTHING;

-- editor：内容相关 + 内容统计，不含 ops:read / user / role / setting / audit
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.code IN (
    'post:read', 'post:create', 'post:update', 'post:publish', 'post:delete',
    'comment:moderate', 'file:upload', 'stats:read'
)
WHERE r.code = 'editor'
ON CONFLICT DO NOTHING;

-- reader：无后台权限点，登录态由 user_roles 提供

-- ------------------------------------------------------------
-- 技术栈分类
-- ------------------------------------------------------------

INSERT INTO skill_categories (name, sort) VALUES
    ('语言',        10),
    ('框架与库',    20),
    ('数据库与存储', 30),
    ('工程与运维',  40),
    ('AI 应用',     50)
ON CONFLICT DO NOTHING;

-- ------------------------------------------------------------
-- 站点配置
-- ------------------------------------------------------------

INSERT INTO settings (key, value, description) VALUES
    ('site_info', '{
        "title": "OwnBlog",
        "subtitle": "写代码，也写生活",
        "author": "站长",
        "description": "",
        "keywords": [],
        "icp": "",
        "social": { "github": "", "email": "", "juejin": "" }
    }', '站点基本信息，前台 Header/Footer/SEO 取这个'),

    ('feature_flags', '{
        "allowRegister": true,
        "requireEmailVerify": false,
        "commentNeedAudit": true,
        "showMap": true,
        "showStats": true
    }', '功能开关：注册、邮箱验证、评论先审、地图、统计'),

    ('security_policy', '{
        "captchaTtlSec": 120,
        "registerPerHour": 3,
        "registerPerDay": 10,
        "loginFailPerAccount": 5,
        "loginLockMin": 15,
        "globalIpPerMin": 300,
        "banLadderMin": [5, 30, 120, 1440],
        "ipWhitelist": ["127.0.0.1", "::1"]
    }', '风控阈值，改完立即生效不用重启'),

    ('ops_thresholds', '{
        "qps": 500,
        "p95Ms": 800,
        "err5xx5min": 20,
        "dbWait": 5,
        "redisHitRate": 80
    }', '监控告警阈值')
ON CONFLICT (key) DO NOTHING;

-- ------------------------------------------------------------
-- 可选：一篇示例文章，用于验证列表与详情能跑通
-- 上线前删掉：DELETE FROM posts WHERE slug = 'hello-world';
-- ------------------------------------------------------------

INSERT INTO categories (name, slug, description, sort) VALUES
    ('随笔', 'essay', '杂记与碎念', 10)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO posts (
    slug, title, summary, content_md, content_html,
    status, visibility, author_id, category_id,
    word_count, reading_time, published_at
)
SELECT
    'hello-world',
    '第一篇：这个站是怎么来的',
    '从一张表结构开始，把想说的东西放进来。',
    '# 第一篇

这是一篇示例文章，用来验证列表、详情、代码高亮是否正常。

```go
func main() {
	fmt.Println("hello, ownblog")
}
```

删掉它：`DELETE FROM posts WHERE slug = ''hello-world'';`
',
    '<h1>第一篇</h1><p>这是一篇示例文章，用来验证列表、详情、代码高亮是否正常。</p>',
    1, 0, u.id, c.id, 60, 1, now()
FROM users u, categories c
WHERE u.username = 'admin' AND c.slug = 'essay'
  AND NOT EXISTS (SELECT 1 FROM posts WHERE slug = 'hello-world');
