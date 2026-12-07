package models

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"ownblog/global"
	"ownblog/utils"
)

// 文章状态常量。与 schema.sql 的 CHECK 约束一致。
const (
	PostDraft     int16 = 0
	PostPublished int16 = 1
	PostArchived  int16 = 2
)

// 文章可见性常量。与 schema.sql 的 ck_posts_visibility 一致。
const (
	VisibilityPublic  int16 = 0 // 所有人可见
	VisibilityLogin   int16 = 1 // 登录可见
	VisibilityPrivate int16 = 2 // 私密
)

// Post 对应 posts 表。content_html 冗余存一份，避免每次列表都跑 Markdown。
// 基础字段（id / 时间戳 / 软删 / 审计操作人）来自 BaseModel；默认命名策略下
// 不再需要 hand-written column tag（见 base.go 顶部警告）。
type Post struct {
	BaseModel
	Slug         string     `json:"slug"`
	Title        string     `json:"title"`
	Summary      string     `json:"summary"`
	CoverURL     string     `json:"coverUrl"`
	ContentMD    string     `json:"contentMd,omitempty"`
	ContentHTML  string     `json:"contentHtml,omitempty"`
	TOC          *string    `gorm:"type:jsonb" json:"toc,omitempty"`
	Status       int16      `json:"status"`
	Visibility   int16      `json:"visibility"`
	AuthorID     int64      `json:"authorId"`
	CategoryID   *int64     `json:"categoryId"`
	ViewCount    int64      `json:"viewCount"`
	LikeCount    int64      `json:"likeCount"`
	CommentCount int64      `json:"commentCount"`
	WordCount    int        `json:"wordCount"`
	ReadingTime  int        `json:"readingTime"`
	IsPinned     bool       `json:"isPinned"`
	AllowComment bool       `json:"allowComment"`
	PublishedAt  *time.Time `json:"publishedAt"`
}

func (Post) TableName() string { return "posts" }

// PostListItem 是列表项：不带正文，减小响应体。
type PostListItem struct {
	ID           int64      `json:"id"`
	Slug         string     `json:"slug"`
	Title        string     `json:"title"`
	Summary      string     `json:"summary"`
	CoverURL     string     `json:"coverUrl"`
	CategoryID   *int64     `json:"categoryId"`
	Category     string     `json:"category,omitempty"`
	Tags         []string   `json:"tags"`
	ViewCount    int64      `json:"viewCount"`
	LikeCount    int64      `json:"likeCount"`
	CommentCount int64      `json:"commentCount"`
	ReadingTime  int        `json:"readingTime"`
	IsPinned     bool       `json:"isPinned"`
	Status       int16      `json:"status"`
	PublishedAt  *time.Time `json:"publishedAt"`
	UpdatedAt    *time.Time `json:"updatedAt"`
}

// PostDetail 是详情：带正文与作者。
type PostDetail struct {
	Post
	Author   PublicUser `json:"author"`
	Category string     `json:"category,omitempty"`
	Tags     []string   `json:"tags"`
	Liked    bool       `json:"liked"`
	PrevSlug string     `json:"prevSlug,omitempty"`
	NextSlug string     `json:"nextSlug,omitempty"`
}

// ListPosts 查已发布文章列表。
// 注意：这里的过滤条件全部走参数绑定，没有任何字符串拼接。
// sortWhitelist 把前端字段名映射成安全列名。
// 绝不把前端字符串直接拼进 ORDER BY。只有文章列表排序用，所以留在本文件。
var sortWhitelist = map[string]string{
	"publishedAt": "published_at",
	"createdAt":   "created_at",
	"updatedAt":   "updated_at",
	"viewCount":   "view_count",
	"likeCount":   "like_count",
	"sort":        "sort",
	"lastSeen":    "last_seen",
}

// parseSort 返回可直接拼进 ORDER BY 的子句，非法项被丢弃。
// 兜底永远追加 id DESC，保证分页稳定（否则同值行顺序会变，翻页重复）。
func parseSort(items []utils.SortItem, fallback string) string {
	var parts []string
	for _, it := range items {
		col, ok := sortWhitelist[it.Field]
		if !ok {
			continue
		}
		dir := "DESC"
		if strings.EqualFold(it.Order, "asc") {
			dir = "ASC"
		}
		parts = append(parts, col+" "+dir)
	}
	if len(parts) == 0 && fallback != "" {
		parts = append(parts, fallback)
	}
	parts = append(parts, "id DESC")
	return strings.Join(parts, ", ")
}

func ListPosts(ctx context.Context, q *ListPostsQuery) ([]PostListItem, int64, error) {
	tx := global.DB.WithContext(ctx).Table("posts AS p").
		Where("p.deleted_at IS NULL")

	// 前台只看已发布；后台按传入的 status 过滤
	if q.Status == nil {
		tx = tx.Where("p.status = ?", PostPublished)
	} else {
		tx = tx.Where("p.status = ?", *q.Status)
	}
	if q.CategoryID != nil {
		tx = tx.Where("p.category_id = ?", *q.CategoryID)
	}
	if q.Keyword != "" {
		// pg_trgm 的 ILIKE 走 GIN 索引；参数绑定，不是拼接
		tx = tx.Where("p.title ILIKE ?", "%"+q.Keyword+"%")
	}
	if q.Tag != "" {
		tx = tx.Where(`EXISTS (
			SELECT 1 FROM post_tags pt
			JOIN tags t ON t.id = pt.tag_id
			WHERE pt.post_id = p.id AND t.slug = ?)`, q.Tag)
	}

	var total int64
	if q.WithTotal {
		if err := tx.Count(&total).Error; err != nil {
			return nil, 0, utils.ErrInternal.WithErr(err)
		}
	}

	var rows []PostListItem
	err := tx.Select(`
			p.id, p.slug, p.title, p.summary, p.cover_url, p.category_id,
			p.view_count, p.like_count, p.comment_count, p.reading_time,
			p.is_pinned, p.status, p.published_at, p.updated_at`).
		Order(parseSort(q.Sort, "p.published_at DESC")).
		Limit(q.PerPage).Offset(q.Offset()).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, utils.ErrInternal.WithErr(err)
	}

	// 空结果必须给 []，不能给 nil —— nil 序列化成 null，
	// 前端 posts.length 会直接报错（这个坑很常见）
	if rows == nil {
		rows = []PostListItem{}
	}

	if err := fillTagsAndCategory(ctx, rows); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// fillTagsAndCategory 批量补标签与分类名，避免 N+1 查询。
func fillTagsAndCategory(ctx context.Context, rows []PostListItem) error {
	if len(rows) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(rows))
	catIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
		if r.CategoryID != nil {
			catIDs = append(catIDs, *r.CategoryID)
		}
	}

	type tagRow struct {
		PostID int64
		Name   string
	}
	var tags []tagRow
	// 保留原生 SQL：一条 IN 查询批量取标签，避免逐篇查造成 N+1（GORM 链式反而更难读）。
	if err := global.DB.WithContext(ctx).Raw(`
		SELECT pt.post_id, t.name
		FROM post_tags pt JOIN tags t ON t.id = pt.tag_id
		WHERE pt.post_id IN ?`, ids).Scan(&tags).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}

	tagMap := make(map[int64][]string, len(rows))
	for _, t := range tags {
		tagMap[t.PostID] = append(tagMap[t.PostID], t.Name)
	}

	catMap := map[int64]string{}
	if len(catIDs) > 0 {
		type catRow struct {
			ID   int64
			Name string
		}
		var cats []catRow
		// 保留原生 SQL：同样是一条 IN 批量查询，换成 GORM 也要拼 IN 且更长。
		if err := global.DB.WithContext(ctx).Raw(`SELECT id, name FROM categories WHERE id IN ?`, catIDs).Scan(&cats).Error; err != nil {
			global.LOG.Warn("批量取分类名失败", zapErr(err))
		}
		for _, c := range cats {
			catMap[c.ID] = c.Name
		}
	}

	for i := range rows {
		rows[i].Tags = tagMap[rows[i].ID]
		if rows[i].Tags == nil {
			rows[i].Tags = []string{}
		}
		if rows[i].CategoryID != nil {
			rows[i].Category = catMap[*rows[i].CategoryID]
		}
	}
	return nil
}

// GetPostDetail 按 id 或 slug 查详情。userID 为 0 表示未登录。
func GetPostDetail(ctx context.Context, idOrSlug string, userID int64) (*PostDetail, error) {
	var p Post
	tx := global.DB.WithContext(ctx)
	if id, err := strconv.ParseInt(idOrSlug, 10, 64); err == nil {
		tx = tx.Where("id = ?", id)
	} else {
		tx = tx.Where("slug = ?", idOrSlug)
	}

	err := tx.First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.ErrNotFound.WithDetail("文章不存在或已删除")
	}
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}

	// 草稿/归档/私密文章：非作者或没有权限的人一律 404，不返回 403。
	// 403 等于告诉对方"这个 id 存在"，可以被枚举。
	if p.Status != PostPublished {
		if userID == 0 || (userID != p.AuthorID && !HasPerm(ctx, userID, "post:read")) {
			return nil, utils.ErrNotFound.WithDetail("文章不存在或已删除")
		}
	}

	d := &PostDetail{Post: p, Tags: []string{}}

	var author User
	if err := global.DB.WithContext(ctx).Select("id, username, nickname, avatar_url, bio, github, website").
		First(&author, p.AuthorID).Error; err == nil {
		d.Author = author.ToPublic()
	}
	if p.CategoryID != nil {
		var name string
		if err := global.DB.WithContext(ctx).Model(&Category{}).
			Where("id = ?", *p.CategoryID).Limit(1).Pluck("name", &name).Error; err != nil {
			global.LOG.Warn("取文章分类名失败", zapErr(err))
		}
		d.Category = name
	}
	// 保留原生 SQL：post_tags JOIN tags 的投影查询，换成 GORM 需要 Preload/多表关联，更长。
	if err := global.DB.WithContext(ctx).Raw(`
		SELECT t.name FROM post_tags pt JOIN tags t ON t.id = pt.tag_id
		WHERE pt.post_id = ?`, p.ID).Scan(&d.Tags).Error; err != nil {
		global.LOG.Warn("取文章标签失败", zapErr(err))
	}

	if userID > 0 {
		var n int64
		// target_type=1 表示点赞对象是文章（与 schema 的 ck_likes_target_type 一致）
		if err := global.DB.WithContext(ctx).Table("likes").
			Where("user_id = ? AND target_type = ? AND target_id = ?", userID, 1, p.ID).
			Count(&n).Error; err != nil {
			global.LOG.Warn("查询点赞状态失败", zapErr(err))
		}
		d.Liked = n > 0
	}

	// 上下篇：按发布时间相邻。保留原生 SQL：这是同表相邻行窗口查询，GORM 链式表达冗长。
	var prev, next string
	if err := global.DB.WithContext(ctx).Raw(`
		SELECT slug FROM posts
		WHERE status = ? AND deleted_at IS NULL AND published_at < ?
		ORDER BY published_at DESC LIMIT 1`, PostPublished, p.PublishedAt).Scan(&prev).Error; err != nil {
		global.LOG.Warn("查上一篇失败", zapErr(err))
	}
	if err := global.DB.WithContext(ctx).Raw(`
		SELECT slug FROM posts
		WHERE status = ? AND deleted_at IS NULL AND published_at > ?
		ORDER BY published_at ASC LIMIT 1`, PostPublished, p.PublishedAt).Scan(&next).Error; err != nil {
		global.LOG.Warn("查下一篇失败", zapErr(err))
	}
	d.PrevSlug, d.NextSlug = prev, next

	return d, nil
}

// TouchView 浏览量 +1。失败只记日志，不影响正文返回。
func TouchView(ctx context.Context, id int64) {
	if err := global.DB.WithContext(ctx).Model(&Post{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error; err != nil {
		global.LOG.Warn("更新浏览量失败", zapErr(err))
	}
}
