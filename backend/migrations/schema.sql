-- ============================================================
-- OwnBlog 数据库结构
-- 用法：psql "postgres://..." -v ON_ERROR_STOP=1 -f schema.sql
-- 全部 IF NOT EXISTS，可重复执行；重建请先 DROP DATABASE
-- 共 28 张表：25 张业务 + 3 张运维
-- ============================================================

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- ------------------------------------------------------------
-- 一、用户与权限
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL    PRIMARY KEY,
    username      VARCHAR(40)  NOT NULL,
    email         VARCHAR(120) NOT NULL,
    password_hash VARCHAR(100) NOT NULL,
    nickname      VARCHAR(40)  NOT NULL DEFAULT '',
    avatar_url    VARCHAR(500) NOT NULL DEFAULT '',
    bio           VARCHAR(300) NOT NULL DEFAULT '',
    website       VARCHAR(200) NOT NULL DEFAULT '',
    github        VARCHAR(100) NOT NULL DEFAULT '',
    status        SMALLINT     NOT NULL DEFAULT 1,
    last_login_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ,
    CONSTRAINT ck_users_status CHECK (status IN (0, 1, 2))
);

COMMENT ON TABLE  users            IS '用户：站长 + 可选注册读者';
COMMENT ON COLUMN users.status     IS '0 禁用 1 正常 2 待验证邮箱';
COMMENT ON COLUMN users.deleted_at IS '非空 = 已注销（匿名化历史评论后软删）';

CREATE UNIQUE INDEX IF NOT EXISTS uk_users_username ON users (lower(username)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uk_users_email    ON users (lower(email))    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS roles (
    id          BIGSERIAL   PRIMARY KEY,
    code        VARCHAR(40) NOT NULL UNIQUE,
    name        VARCHAR(40) NOT NULL,
    description VARCHAR(200) NOT NULL DEFAULT '',
    is_system   BOOLEAN     NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE roles IS '角色：super_admin / editor / reader，is_system 的不许删';

CREATE TABLE IF NOT EXISTS permissions (
    id          BIGSERIAL   PRIMARY KEY,
    code        VARCHAR(60) NOT NULL UNIQUE,
    name        VARCHAR(60) NOT NULL,
    group_name  VARCHAR(40) NOT NULL DEFAULT '',
    description VARCHAR(200) NOT NULL DEFAULT ''
);

COMMENT ON TABLE  permissions            IS '权限点，代码里只认 code';
COMMENT ON COLUMN permissions.code       IS '如 post:create / ops:read，冒号分段';
COMMENT ON COLUMN permissions.group_name IS '后台菜单分组用';

CREATE TABLE IF NOT EXISTS user_roles (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

-- ------------------------------------------------------------
-- 二、内容
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS categories (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(40)  NOT NULL,
    slug        VARCHAR(60)  NOT NULL UNIQUE,
    description VARCHAR(200) NOT NULL DEFAULT '',
    sort        INT          NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE categories IS '分类：单层，不做树';

CREATE TABLE IF NOT EXISTS tags (
    id         BIGSERIAL   PRIMARY KEY,
    name       VARCHAR(40) NOT NULL,
    slug       VARCHAR(60) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS posts (
    id            BIGSERIAL    PRIMARY KEY,
    slug          VARCHAR(160) NOT NULL,
    title         VARCHAR(200) NOT NULL,
    summary       VARCHAR(500) NOT NULL DEFAULT '',
    cover_url     VARCHAR(500) NOT NULL DEFAULT '',
    content_md    TEXT         NOT NULL DEFAULT '',
    content_html  TEXT         NOT NULL DEFAULT '',
    toc           JSONB,
    status        SMALLINT     NOT NULL DEFAULT 0,
    visibility    SMALLINT     NOT NULL DEFAULT 0,
    author_id     BIGINT       NOT NULL REFERENCES users(id),
    category_id   BIGINT       REFERENCES categories(id),
    view_count    BIGINT       NOT NULL DEFAULT 0,
    like_count    BIGINT       NOT NULL DEFAULT 0,
    comment_count BIGINT       NOT NULL DEFAULT 0,
    word_count    INT          NOT NULL DEFAULT 0,
    reading_time  INT          NOT NULL DEFAULT 0,
    is_pinned     BOOLEAN      NOT NULL DEFAULT false,
    allow_comment BOOLEAN      NOT NULL DEFAULT true,
    published_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ,
    CONSTRAINT ck_posts_status     CHECK (status IN (0, 1, 2)),
    CONSTRAINT ck_posts_visibility CHECK (visibility IN (0, 1, 2))
);

COMMENT ON TABLE  posts               IS '文章主表';
COMMENT ON COLUMN posts.status        IS '0 草稿 1 已发布 2 归档';
COMMENT ON COLUMN posts.visibility    IS '0 公开 1 登录可见 2 私密';
COMMENT ON COLUMN posts.content_html  IS '渲染结果冗余存一份，避免每次列表/详情都跑 Markdown';
COMMENT ON COLUMN posts.reading_time  IS '预计阅读分钟数，按 400 字/分估算';
COMMENT ON COLUMN posts.published_at  IS '首次发布时间，重新发布不覆盖';

CREATE UNIQUE INDEX IF NOT EXISTS uk_posts_slug     ON posts (slug) WHERE deleted_at IS NULL;
CREATE INDEX        IF NOT EXISTS idx_posts_feed    ON posts (status, published_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX        IF NOT EXISTS idx_posts_author  ON posts (author_id, created_at DESC);
CREATE INDEX        IF NOT EXISTS idx_posts_category ON posts (category_id, published_at DESC);
CREATE INDEX        IF NOT EXISTS idx_posts_title_trgm ON posts USING gin (title gin_trgm_ops);

CREATE TABLE IF NOT EXISTS post_tags (
    post_id BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    tag_id  BIGINT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_post_tags_tag ON post_tags (tag_id);

CREATE TABLE IF NOT EXISTS post_revisions (
    id         BIGSERIAL    PRIMARY KEY,
    post_id    BIGINT       NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    title      VARCHAR(200) NOT NULL,
    content_md TEXT         NOT NULL,
    editor_id  BIGINT       NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE post_revisions IS '文章历史版本，每次保存前插一条，用于误改找回';

CREATE INDEX IF NOT EXISTS idx_post_revisions_post ON post_revisions (post_id, created_at DESC);

-- ------------------------------------------------------------
-- 三、互动
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS comments (
    id         BIGSERIAL     PRIMARY KEY,
    post_id    BIGINT        NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id    BIGINT        NOT NULL REFERENCES users(id),
    parent_id  BIGINT        REFERENCES comments(id) ON DELETE CASCADE,
    root_id    BIGINT        REFERENCES comments(id) ON DELETE CASCADE,
    reply_to   BIGINT        REFERENCES users(id),
    content    VARCHAR(2000) NOT NULL,
    like_count BIGINT        NOT NULL DEFAULT 0,
    status     SMALLINT      NOT NULL DEFAULT 0,
    ip_region  VARCHAR(64)   NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ   NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT ck_comments_status CHECK (status IN (0, 1, 2, 3))
);

COMMENT ON TABLE  comments          IS '评论：两级，不做无限嵌套';
COMMENT ON COLUMN comments.status   IS '0 待审 1 正常 2 隐藏 3 删除';
COMMENT ON COLUMN comments.root_id  IS '所属顶层评论；自身是顶层时为 NULL';
COMMENT ON COLUMN comments.reply_to IS '被回复人，用于渲染「回复 @xx」';

CREATE INDEX IF NOT EXISTS idx_comments_post   ON comments (post_id, root_id, created_at) WHERE status = 1;
CREATE INDEX IF NOT EXISTS idx_comments_pending ON comments (created_at DESC) WHERE status = 0;

CREATE TABLE IF NOT EXISTS likes (
    id          BIGSERIAL   PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_type SMALLINT    NOT NULL,
    target_id   BIGINT      NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uk_likes_user_target UNIQUE (user_id, target_type, target_id),
    CONSTRAINT ck_likes_target_type CHECK (target_type IN (1, 2))
);

COMMENT ON TABLE  likes             IS '点赞（多态：1 文章 2 评论）';
COMMENT ON COLUMN likes.target_type IS '1 post 2 comment';

CREATE INDEX IF NOT EXISTS idx_likes_target ON likes (target_type, target_id, created_at DESC);

-- ------------------------------------------------------------
-- 四、展示
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS skill_categories (
    id   BIGSERIAL   PRIMARY KEY,
    name VARCHAR(40) NOT NULL,
    sort INT         NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS skills (
    id           BIGSERIAL    PRIMARY KEY,
    category_id  BIGINT       NOT NULL REFERENCES skill_categories(id) ON DELETE CASCADE,
    name         VARCHAR(64)  NOT NULL,
    icon         VARCHAR(200) NOT NULL DEFAULT '',
    level        SMALLINT     NOT NULL DEFAULT 3,
    years        NUMERIC(3,1) NOT NULL DEFAULT 0,
    description  VARCHAR(500) NOT NULL DEFAULT '',
    evidence_url VARCHAR(300) NOT NULL DEFAULT '',
    sort         INT          NOT NULL DEFAULT 0,
    is_visible   BOOLEAN      NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_skills_level CHECK (level BETWEEN 1 AND 5)
);

COMMENT ON TABLE  skills             IS '技术栈；level 1了解 2用过 3熟练 4主力 5精通';
COMMENT ON COLUMN skills.description IS '必填：用它做过什么，这句比进度条有用';

CREATE TABLE IF NOT EXISTS projects (
    id          BIGSERIAL    PRIMARY KEY,
    slug        VARCHAR(120) NOT NULL UNIQUE,
    name        VARCHAR(120) NOT NULL,
    summary     VARCHAR(300) NOT NULL DEFAULT '',
    cover_url   VARCHAR(500) NOT NULL DEFAULT '',
    role        VARCHAR(60)  NOT NULL DEFAULT '',
    tech_stack  VARCHAR(300) NOT NULL DEFAULT '',
    content_md  TEXT         NOT NULL DEFAULT '',
    repo_url    VARCHAR(300) NOT NULL DEFAULT '',
    demo_url    VARCHAR(300) NOT NULL DEFAULT '',
    started_at  DATE,
    ended_at    DATE,
    is_featured BOOLEAN      NOT NULL DEFAULT false,
    status      SMALLINT     NOT NULL DEFAULT 1,
    sort        INT          NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at  TIMESTAMPTZ,
    CONSTRAINT ck_projects_status CHECK (status IN (0, 1))
);

COMMENT ON COLUMN projects.tech_stack IS '逗号分隔，详情页再展开';

CREATE TABLE IF NOT EXISTS experiences (
    id          BIGSERIAL    PRIMARY KEY,
    company     VARCHAR(120) NOT NULL,
    title       VARCHAR(120) NOT NULL,
    kind        SMALLINT     NOT NULL DEFAULT 1,
    start_at    DATE         NOT NULL,
    end_at      DATE,
    description VARCHAR(1000) NOT NULL DEFAULT '',
    sort        INT          NOT NULL DEFAULT 0,
    is_visible  BOOLEAN      NOT NULL DEFAULT true,
    CONSTRAINT ck_experiences_kind CHECK (kind IN (1, 2))
);

COMMENT ON COLUMN experiences.kind  IS '1 工作 2 教育';
COMMENT ON COLUMN experiences.end_at IS 'NULL = 至今';

CREATE TABLE IF NOT EXISTS interests (
    id         BIGSERIAL    PRIMARY KEY,
    category   VARCHAR(20)  NOT NULL,
    title      VARCHAR(120) NOT NULL,
    subtitle   VARCHAR(120) NOT NULL DEFAULT '',
    cover_url  VARCHAR(500) NOT NULL DEFAULT '',
    note       VARCHAR(300) NOT NULL DEFAULT '',
    link_url   VARCHAR(300) NOT NULL DEFAULT '',
    sort       INT          NOT NULL DEFAULT 0,
    is_visible BOOLEAN      NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_interests_category CHECK (category IN ('music', 'game', 'reading', 'life'))
);

COMMENT ON TABLE  interests          IS '爱好与音乐：music/game/reading/life';
COMMENT ON COLUMN interests.subtitle IS '音乐填艺人，书填作者';
COMMENT ON COLUMN interests.note     IS '一句为什么喜欢，必填';

CREATE INDEX IF NOT EXISTS idx_interests_category ON interests (category, sort);

CREATE TABLE IF NOT EXISTS friend_links (
    id          BIGSERIAL    PRIMARY KEY,
    name        VARCHAR(80)  NOT NULL,
    url         VARCHAR(300) NOT NULL,
    avatar_url  VARCHAR(500) NOT NULL DEFAULT '',
    description VARCHAR(200) NOT NULL DEFAULT '',
    sort        INT          NOT NULL DEFAULT 0,
    is_visible  BOOLEAN      NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS footprints (
    id         BIGSERIAL    PRIMARY KEY,
    country    VARCHAR(40)  NOT NULL DEFAULT '中国',
    province   VARCHAR(40)  NOT NULL DEFAULT '',
    city       VARCHAR(60)  NOT NULL,
    lng        NUMERIC(9,6) NOT NULL,
    lat        NUMERIC(9,6) NOT NULL,
    first_seen DATE         NOT NULL,
    last_seen  DATE         NOT NULL,
    note       VARCHAR(200) NOT NULL DEFAULT '',
    cover_url  VARCHAR(500) NOT NULL DEFAULT '',
    is_current BOOLEAN      NOT NULL DEFAULT false,
    is_public  BOOLEAN      NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

COMMENT ON TABLE  footprints            IS '我的足迹：点亮去过的城市 + 当前所在（唯一）';
COMMENT ON COLUMN footprints.lng        IS '存城市中心点，不存 GPS 精确坐标';
COMMENT ON COLUMN footprints.is_current IS '全表只能有一行为 true，靠部分唯一索引强制';

CREATE UNIQUE INDEX IF NOT EXISTS uk_footprints_city    ON footprints (province, city);
CREATE UNIQUE INDEX IF NOT EXISTS uk_footprints_current ON footprints (is_current) WHERE is_current;

-- ------------------------------------------------------------
-- 五、文件与统计
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS files (
    id            BIGSERIAL    PRIMARY KEY,
    bucket        VARCHAR(60)  NOT NULL,
    object_key    VARCHAR(300) NOT NULL,
    original_name VARCHAR(200) NOT NULL DEFAULT '',
    mime          VARCHAR(60)  NOT NULL,
    size_bytes    BIGINT       NOT NULL,
    width         INT          NOT NULL DEFAULT 0,
    height        INT          NOT NULL DEFAULT 0,
    uploader_id   BIGINT       NOT NULL REFERENCES users(id),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ,
    CONSTRAINT uk_files_key UNIQUE (bucket, object_key)
);

COMMENT ON TABLE  files            IS '上传文件元信息；物理删除延迟 30 天';
COMMENT ON COLUMN files.object_key IS '{模块}/{yyyymm}/{uuid}.{ext}，不用原文件名';

CREATE INDEX IF NOT EXISTS idx_files_uploader ON files (uploader_id, created_at DESC);

CREATE TABLE IF NOT EXISTS post_daily_stats (
    post_id   BIGINT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    stat_date DATE   NOT NULL,
    pv        BIGINT NOT NULL DEFAULT 0,
    uv        BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (post_id, stat_date)
);

CREATE TABLE IF NOT EXISTS site_stats (
    stat_date    DATE   PRIMARY KEY,
    pv           BIGINT NOT NULL DEFAULT 0,
    uv           BIGINT NOT NULL DEFAULT 0,
    new_users    INT    NOT NULL DEFAULT 0,
    new_posts    INT    NOT NULL DEFAULT 0,
    new_comments INT    NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
    key         VARCHAR(60) PRIMARY KEY,
    value       JSONB       NOT NULL,
    description VARCHAR(200) NOT NULL DEFAULT '',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE settings IS '站点键值配置：site_info / security_policy / ops_thresholds / feature_flags';

CREATE TABLE IF NOT EXISTS audit_logs (
    id          BIGSERIAL   PRIMARY KEY,
    actor_id    BIGINT      REFERENCES users(id),
    action      VARCHAR(60) NOT NULL,
    target_type VARCHAR(40) NOT NULL DEFAULT '',
    target_id   BIGINT,
    detail      JSONB,
    ip          VARCHAR(45) NOT NULL DEFAULT '',
    ua          VARCHAR(300) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE audit_logs IS '后台操作与注册审计，只增不改';

CREATE INDEX IF NOT EXISTS idx_audit_logs_time   ON audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs (action, created_at DESC);

CREATE TABLE IF NOT EXISTS subscribers (
    id         BIGSERIAL    PRIMARY KEY,
    email      VARCHAR(120) NOT NULL UNIQUE,
    status     SMALLINT     NOT NULL DEFAULT 1,
    token      VARCHAR(64)  NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT ck_subscribers_status CHECK (status IN (0, 1))
);

-- ------------------------------------------------------------
-- 六、运维监控（只保留 7 天）
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS request_metrics_minute (
    id             BIGSERIAL    PRIMARY KEY,
    bucket_at      TIMESTAMPTZ  NOT NULL,
    route          VARCHAR(120) NOT NULL,
    method         VARCHAR(8)   NOT NULL,
    status_class   SMALLINT     NOT NULL,
    req_count      BIGINT       NOT NULL DEFAULT 0,
    error_count    BIGINT       NOT NULL DEFAULT 0,
    latency_sum_ms BIGINT       NOT NULL DEFAULT 0,
    latency_max_ms INT          NOT NULL DEFAULT 0,
    latency_p95_ms INT          NOT NULL DEFAULT 0,
    unique_ip      INT          NOT NULL DEFAULT 0,
    CONSTRAINT ck_req_metrics_class CHECK (status_class IN (2, 3, 4, 5)),
    CONSTRAINT uk_req_metrics UNIQUE (bucket_at, route, method, status_class)
);

COMMENT ON COLUMN request_metrics_minute.route      IS 'c.FullPath() 的模式串，不是真实路径';
COMMENT ON COLUMN request_metrics_minute.bucket_at  IS 'date_trunc(minute)，同分钟靠唯一约束合并';
COMMENT ON COLUMN request_metrics_minute.latency_p95_ms IS '近似值：最近 200 样本的第 190 个';

CREATE INDEX IF NOT EXISTS idx_req_metrics_bucket ON request_metrics_minute (bucket_at DESC);
CREATE INDEX IF NOT EXISTS idx_req_metrics_route  ON request_metrics_minute (route, bucket_at DESC);

CREATE TABLE IF NOT EXISTS system_metrics_minute (
    id             BIGSERIAL     PRIMARY KEY,
    bucket_at      TIMESTAMPTZ   NOT NULL UNIQUE,
    goroutines     INT           NOT NULL DEFAULT 0,
    heap_alloc_mb  INT           NOT NULL DEFAULT 0,
    heap_inuse_mb  INT           NOT NULL DEFAULT 0,
    gc_count       INT           NOT NULL DEFAULT 0,
    gc_pause_ms    INT           NOT NULL DEFAULT 0,
    db_open        INT           NOT NULL DEFAULT 0,
    db_in_use      INT           NOT NULL DEFAULT 0,
    db_wait        INT           NOT NULL DEFAULT 0,
    redis_used_mb  INT           NOT NULL DEFAULT 0,
    redis_hit_rate NUMERIC(5,2)  NOT NULL DEFAULT 0,
    redis_conn     INT           NOT NULL DEFAULT 0,
    cpu_percent    NUMERIC(5,2)  NOT NULL DEFAULT 0,
    rss_mb         INT           NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS ops_alerts (
    id         BIGSERIAL     PRIMARY KEY,
    level      SMALLINT      NOT NULL DEFAULT 1,
    metric     VARCHAR(40)   NOT NULL,
    value      NUMERIC(12,2) NOT NULL DEFAULT 0,
    threshold  NUMERIC(12,2) NOT NULL DEFAULT 0,
    message    VARCHAR(300)  NOT NULL DEFAULT '',
    read_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT ck_ops_alerts_level CHECK (level IN (1, 2))
);

CREATE INDEX IF NOT EXISTS idx_ops_alerts_unread ON ops_alerts (created_at DESC) WHERE read_at IS NULL;

-- ------------------------------------------------------------
-- 七、审计与软删补丁（v5 · B 批 · 幂等）
-- 全 28 张表统一补 created_at / updated_at / deleted_at 与
-- created_by / updated_by / deleted_by。已有列靠 IF NOT EXISTS 跳过，
-- 可重复执行；不改原有主键、不删列，重建开发库即可验证。
-- ------------------------------------------------------------
DO $$
DECLARE
    t text;
    tables text[] := ARRAY[
        'users', 'roles', 'permissions', 'user_roles', 'role_permissions',
        'categories', 'tags', 'posts', 'post_tags', 'post_revisions',
        'comments', 'likes', 'skill_categories', 'skills', 'projects',
        'experiences', 'interests', 'friend_links', 'footprints', 'files',
        'post_daily_stats', 'site_stats', 'settings', 'audit_logs', 'subscribers',
        'request_metrics_minute', 'system_metrics_minute', 'ops_alerts'
    ];
BEGIN
    FOREACH t IN ARRAY tables LOOP
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now()', t);
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now()', t);
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ', t);
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS created_by BIGINT', t);
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS updated_by BIGINT', t);
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS deleted_by BIGINT', t);
    END LOOP;
END $$;

-- 业务唯一键要排除已软删行：去掉内联 UNIQUE 约束，改部分唯一索引（WHERE deleted_at IS NULL）。
-- 关联表（user_roles / role_permissions / post_tags）是复合主键，唯一性由主键保证，
-- 其关联行由业务物理覆盖写（replaceTags）或从不软删，故不在此改造。
ALTER TABLE categories DROP CONSTRAINT IF EXISTS categories_slug_key;
CREATE UNIQUE INDEX IF NOT EXISTS uk_categories_slug ON categories (slug) WHERE deleted_at IS NULL;

ALTER TABLE tags DROP CONSTRAINT IF EXISTS tags_slug_key;
CREATE UNIQUE INDEX IF NOT EXISTS uk_tags_slug ON tags (slug) WHERE deleted_at IS NULL;

ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_slug_key;
CREATE UNIQUE INDEX IF NOT EXISTS uk_projects_slug ON projects (slug) WHERE deleted_at IS NULL;

COMMENT ON COLUMN posts.created_by IS '创建人 user id；由 model hook 从请求 context 自动填';
COMMENT ON COLUMN posts.updated_by IS '最后更新人 user id';
COMMENT ON COLUMN posts.deleted_by IS '删除人 user id（软删时写）';
