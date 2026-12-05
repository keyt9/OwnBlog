package models

import (
	"context"
	"errors"
	"strconv"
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
type Post struct {
	ID           int64          `gorm:"primaryKey" json:"id"`
	Slug         string         `gorm:"column:slug" json:"slug"`
	Title        string         `gorm:"column:title" json:"title"`
	Summary      string         `gorm:"column:summary" json:"summary"`
	CoverURL     string         `gorm:"column:cover_url" json:"coverUrl"`
	ContentMD    string         `gorm:"column:content_md" json:"contentMd,omitempty"`
	ContentHTML  string         `gorm:"column:content_html" json:"contentHtml,omitempty"`
	TOC          *string        `gorm:"column:toc;type:jsonb" json:"toc,omitempty"`
	Status       int16          `gorm:"column:status" json:"status"`
	Visibility   int16          `gorm:"column:visibility" json:"visibility"`
	AuthorID     int64          `gorm:"column:author_id" json:"authorId"`
	CategoryID   *int64         `gorm:"column:category_id" json:"categoryId"`
	ViewCount    int64          `gorm:"column:view_count" json:"viewCount"`
	LikeCount    int64          `gorm:"column:like_count" json:"likeCount"`
	CommentCount int64          `gorm:"column:comment_count" json:"commentCount"`
	WordCount    int            `gorm:"column:word_count" json:"wordCount"`
	ReadingTime  int            `gorm:"column:reading_time" json:"readingTime"`
	IsPinned     bool           `gorm:"column:is_pinned" json:"isPinned"`
	AllowComment bool           `gorm:"column:allow_comment" json:"allowComment"`
	PublishedAt  *time.Time     `gorm:"column:published_at" json:"publishedAt"`
	CreatedAt    time.Time      `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time      `gorm:"column:updated_at" json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at" json:"-"`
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
		Order(utils.ParseSort(q.Sort, "p.published_at DESC")).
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
		PostID int64  `gorm:"column:post_id"`
		Name   string `gorm:"column:name"`
	}
	var tags []tagRow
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
			ID   int64  `gorm:"column:id"`
			Name string `gorm:"column:name"`
		}
		var cats []catRow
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

// GetPostDetail 按 id 或 slug 查详情。uid 为 0 表示未登录。
func GetPostDetail(ctx context.Context, idOrSlug string, uid int64) (*PostDetail, error) {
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
		if uid == 0 || (uid != p.AuthorID && !HasPerm(ctx, uid, "post:read")) {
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
		if err := global.DB.WithContext(ctx).Raw(`SELECT name FROM categories WHERE id = ?`, *p.CategoryID).Scan(&name).Error; err != nil {
			global.LOG.Warn("取文章分类名失败", zapErr(err))
		}
		d.Category = name
	}
	if err := global.DB.WithContext(ctx).Raw(`
		SELECT t.name FROM post_tags pt JOIN tags t ON t.id = pt.tag_id
		WHERE pt.post_id = ?`, p.ID).Scan(&d.Tags).Error; err != nil {
		global.LOG.Warn("取文章标签失败", zapErr(err))
	}

	if uid > 0 {
		var liked bool
		if err := global.DB.WithContext(ctx).Raw(
			`SELECT EXISTS (SELECT 1 FROM likes WHERE user_id = ? AND target_type = 1 AND target_id = ?)`,
			uid, p.ID).Scan(&liked).Error; err != nil {
			global.LOG.Warn("查询点赞状态失败", zapErr(err))
		}
		d.Liked = liked
	}

	// 上下篇：按发布时间相邻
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
