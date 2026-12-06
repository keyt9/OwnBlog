package models

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"ownblog/global"
	"ownblog/utils"
)

// CreatePostRequest 是 POST /admin/posts/create 的 body。
// 入参统一放 models：controllers 要用、models 本身也要用，放 controllers 会循环依赖。
type CreatePostRequest struct {
	Title        string  `json:"title"`
	Slug         string  `json:"slug"`
	Summary      string  `json:"summary"`
	CoverURL     string  `json:"coverUrl"`
	ContentMD    string  `json:"contentMd"`
	CategoryID   *int64  `json:"categoryId"`
	TagIDs       []int64 `json:"tagIds"`
	Status       int16   `json:"status"`
	Visibility   int16   `json:"visibility"`
	AllowComment *bool   `json:"allowComment"`
}

// UpdatePostRequest 是更新入参。语义为「整表覆盖」：
// 前端提交完整表单，不传的字段按空值处理——否则分不清"没改"和"改成空"。
type UpdatePostRequest struct {
	ID int64 `json:"id"`
	CreatePostRequest
}

// Validate 校验创建入参，返回第一条错误说明。
func (r *CreatePostRequest) Validate() string {
	r.Title = strings.TrimSpace(r.Title)
	if r.Title == "" {
		return "标题不能为空"
	}
	if len([]rune(r.Title)) > 100 {
		return "标题最多 100 字"
	}
	if len([]rune(r.ContentMD)) > 200000 {
		return "正文过长（上限 20 万字）"
	}
	if r.Status != PostDraft && r.Status != PostPublished && r.Status != PostArchived {
		return "status 只能是 0、1、2"
	}
	if r.Visibility != VisibilityPublic && r.Visibility != VisibilityLogin && r.Visibility != VisibilityPrivate {
		return "visibility 只能是 0、1、2"
	}
	return ""
}

// Validate 更新入参多一步 id 校验。
func (r *UpdatePostRequest) Validate() string {
	if r.ID <= 0 {
		return "id 不能为空"
	}
	return r.CreatePostRequest.Validate()
}

// SuggestSlug 生成文章 URL 短链，带日期前缀。
// 中文标题没法可靠音译，过滤后为空时退化成「日期 + 随机后缀」。
func SuggestSlug(title string) string {
	return utils.SlugFromName(title, "post", true)
}

// CreatePost 建文章：渲染 Markdown、算字数与阅读时长、写标签，全部在一个事务里。
func CreatePost(ctx context.Context, req *CreatePostRequest, authorID int64) (*Post, error) {
	html, err := RenderMarkdown(req.ContentMD)
	if err != nil {
		return nil, utils.ErrInvalidParam.WithDetail("Markdown 渲染失败").WithErr(err)
	}
	plain := PlainText(req.ContentMD)

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = SuggestSlug(req.Title)
	}
	if !utils.IsValidSlug(slug) {
		return nil, utils.ErrInvalidParam.WithDetail("slug 只能用小写字母、数字和连字符，例如 go-gc")
	}

	allowComment := true
	if req.AllowComment != nil {
		allowComment = *req.AllowComment
	}

	p := &Post{
		Slug:         slug,
		Title:        strings.TrimSpace(req.Title),
		Summary:      MakeSummary(req.Summary, plain, 120),
		CoverURL:     req.CoverURL,
		ContentMD:    req.ContentMD,
		ContentHTML:  html,
		Status:       req.Status,
		Visibility:   req.Visibility,
		AuthorID:     authorID,
		CategoryID:   req.CategoryID,
		WordCount:    WordCount(plain),
		ReadingTime:  ReadingTime(plain),
		AllowComment: allowComment,
	}
	if p.Status == PostPublished {
		now := time.Now().UTC()
		p.PublishedAt = &now
	}

	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		return replaceTags(tx, p.ID, req.TagIDs)
	})
	if err != nil {
		if utils.IsUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail("slug「" + slug + "」已被占用，换一个")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	return p, nil
}

// UpdatePost 覆盖式更新。canAny 表示有 post:update 且能改别人文章（超管）。
func UpdatePost(ctx context.Context, req *UpdatePostRequest, userID int64, canAny bool) (*Post, error) {
	var p Post
	if err := global.DB.WithContext(ctx).First(&p, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.ErrNotFound.WithDetail("文章不存在")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	if p.AuthorID != userID && !canAny {
		return nil, utils.ErrNotFound.WithDetail("文章不存在")
	}

	html, err := RenderMarkdown(req.ContentMD)
	if err != nil {
		return nil, utils.ErrInvalidParam.WithDetail("Markdown 渲染失败").WithErr(err)
	}
	plain := PlainText(req.ContentMD)

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = p.Slug
	}
	if !utils.IsValidSlug(slug) {
		return nil, utils.ErrInvalidParam.WithDetail("slug 格式不合法")
	}

	allowComment := p.AllowComment
	if req.AllowComment != nil {
		allowComment = *req.AllowComment
	}

	// 首次发布才写 publishedAt；重新发布不覆盖，否则文章排序会乱跳
	var publishedAt *time.Time = p.PublishedAt
	if p.Status != PostPublished && req.Status == PostPublished && publishedAt == nil {
		now := time.Now().UTC()
		publishedAt = &now
	}

	updates := map[string]any{
		"slug":          slug,
		"title":         strings.TrimSpace(req.Title),
		"summary":       MakeSummary(req.Summary, plain, 120),
		"cover_url":     req.CoverURL,
		"content_md":    req.ContentMD,
		"content_html":  html,
		"status":        req.Status,
		"visibility":    req.Visibility,
		"category_id":   req.CategoryID,
		"word_count":    WordCount(plain),
		"reading_time":  ReadingTime(plain),
		"allow_comment": allowComment,
		"published_at":  publishedAt,
		"updated_at":    time.Now().UTC(),
	}
	if userID := auditUserID(ctx); userID != nil {
		updates["updated_by"] = *userID // Updates(map) 不触发 hook，显式补操作人
	}

	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Post{}).Where("id = ?", p.ID).Updates(updates).Error; err != nil {
			return err
		}
		return replaceTags(tx, p.ID, req.TagIDs)
	})
	if err != nil {
		if utils.IsUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail("slug「" + slug + "」已被占用，换一个")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}

	return &p, nil
}

// SetPostStatus 发布 / 下线 / 归档。canPublish 已在中间件校验过。
func SetPostStatus(ctx context.Context, id int64, status int16, userID int64, canAny bool) error {
	var p Post
	if err := global.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrNotFound.WithDetail("文章不存在")
		}
		return utils.ErrInternal.WithErr(err)
	}
	if p.AuthorID != userID && !canAny {
		return utils.ErrNotFound.WithDetail("文章不存在")
	}

	updates := map[string]any{"status": status, "updated_at": time.Now().UTC()}
	if status == PostPublished && p.PublishedAt == nil {
		now := time.Now().UTC()
		updates["published_at"] = now
	}
	if id := auditUserID(ctx); id != nil {
		updates["updated_by"] = *id
	}
	if err := global.DB.WithContext(ctx).Model(&Post{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// DeletePost 软删除，进回收站。物理删除由清理任务在 30 天后处理。
func DeletePost(ctx context.Context, id int64, userID int64, canAny bool) error {
	var p Post
	if err := global.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrNotFound.WithDetail("文章不存在")
		}
		return utils.ErrInternal.WithErr(err)
	}
	if p.AuthorID != userID && !canAny {
		return utils.ErrNotFound.WithDetail("文章不存在")
	}
	// 软删进回收站：显式写 deleted_at（不物理删），同时补 deleted_by 审计。
	// 不用 Delete(&Post{})：GORM 软删只更新 deleted_at，读不到结构体里的 deleted_by。
	now := time.Now().UTC()
	updates := map[string]any{"deleted_at": now, "updated_at": now}
	if userID := auditUserID(ctx); userID != nil {
		updates["deleted_by"] = *userID
		updates["updated_by"] = *userID
	}
	if err := global.DB.WithContext(ctx).Model(&Post{}).
		Where("id = ? AND deleted_at IS NULL", p.ID).Updates(updates).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// GetPostForEdit 取后台编辑用的完整数据（含草稿、含标签 id）。
func GetPostForEdit(ctx context.Context, id int64) (map[string]any, error) {
	var p Post
	if err := global.DB.WithContext(ctx).First(&p, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.ErrNotFound.WithDetail("文章不存在")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}

	var tagIDs []int64
	if err := global.DB.WithContext(ctx).Table("post_tags").
		Where("post_id = ?", p.ID).Pluck("tag_id", &tagIDs).Error; err != nil {
		global.LOG.Warn("取文章标签 id 失败", zapErr(err))
	}
	if tagIDs == nil {
		tagIDs = []int64{}
	}

	return map[string]any{
		"id":           p.ID,
		"slug":         p.Slug,
		"title":        p.Title,
		"summary":      p.Summary,
		"coverUrl":     p.CoverURL,
		"contentMd":    p.ContentMD,
		"categoryId":   p.CategoryID,
		"tagIds":       tagIDs,
		"status":       p.Status,
		"visibility":   p.Visibility,
		"allowComment": p.AllowComment,
		"publishedAt":  p.PublishedAt,
		"updatedAt":    p.UpdatedAt,
		"wordCount":    p.WordCount,
		"readingTime":  p.ReadingTime,
	}, nil
}

// replaceTags 覆盖式重写文章的标签关联。
// 保留原生 DELETE + INSERT ... ON CONFLICT：这是「关联行同步」不是业务删除，
// 必须物理删掉旧关联再写新的；若走 GORM 软删，复合主键 (post_id, tag_id) 会因为旧行
// 仍占位而无法重新插入同一个标签（软删关联表需要部分唯一索引才能解决，反而更复杂）。
func replaceTags(tx *gorm.DB, postID int64, tagIDs []int64) error {
	if err := tx.Exec(`DELETE FROM post_tags WHERE post_id = ?`, postID).Error; err != nil {
		return err
	}
	for _, tid := range tagIDs {
		if tid <= 0 {
			continue
		}
		if err := tx.Exec(
			`INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?) ON CONFLICT DO NOTHING`,
			postID, tid,
		).Error; err != nil {
			return err
		}
	}
	return nil
}
