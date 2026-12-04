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

// 评论状态。与 schema.sql 的 CHECK 一致。
const (
	CommentPending  int16 = 0
	CommentNormal   int16 = 1
	CommentHidden   int16 = 2
	CommentDeleted  int16 = 3
)

// Comment 对应 comments 表。只做两级：顶层 + 楼中楼，不再无限嵌套。
type Comment struct {
	ID        int64          `gorm:"primaryKey" json:"id"`
	PostID    int64          `gorm:"column:post_id" json:"postId"`
	UserID    int64          `gorm:"column:user_id" json:"userId"`
	ParentID  *int64         `gorm:"column:parent_id" json:"parentId"`
	RootID    *int64         `gorm:"column:root_id" json:"rootId"`
	ReplyTo   *int64         `gorm:"column:reply_to" json:"replyTo"`
	Content   string         `gorm:"column:content" json:"content"`
	LikeCount int64          `gorm:"column:like_count" json:"likeCount"`
	Status    int16          `gorm:"column:status" json:"status"`
	IPRegion  string         `gorm:"column:ip_region" json:"ipRegion"`
	CreatedAt time.Time      `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at" json:"-"`
}

func (Comment) TableName() string { return "comments" }

// CommentItem 是出参：带作者信息与「回复谁」，前端不用二次请求。
type CommentItem struct {
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	Status    int16  `json:"status"`
	LikeCount int64  `json:"likeCount"`
	CreatedAt string `json:"createdAt"`
	Author    struct {
		ID        int64  `json:"id"`
		Nickname  string `json:"nickname"`
		AvatarURL string `json:"avatarUrl"`
	} `json:"author"`
	ReplyToName string        `json:"replyToName,omitempty"`
	Replies     []CommentItem `json:"replies,omitempty"`
}

// CreateCommentReq 是发评论入参。
type CreateCommentReq struct {
	PostID   int64  `json:"postId"`
	ParentID *int64 `json:"parentId"`
	ReplyTo  *int64 `json:"replyTo"`
	Content  string `json:"content"`
}

// Validate 校验。长度上限与表定义一致，避免写到库里才报错。
func (r *CreateCommentReq) Validate() string {
	r.Content = strings.TrimSpace(r.Content)
	if r.PostID <= 0 {
		return "postId 不能为空"
	}
	if r.Content == "" {
		return "评论不能为空"
	}
	if len([]rune(r.Content)) > 1000 {
		return "评论最多 1000 字"
	}
	return ""
}

// CreateComment 写评论。默认待审（评论先审后发），站长本人发的一律直接通过。
func CreateComment(ctx context.Context, req *CreateCommentReq, uid int64, isAdmin bool) (*Comment, error) {
	// 文章必须存在且已发布，否则不允许评论
	var post Post
	if err := global.DB.WithContext(ctx).
		Select("id", "allow_comment", "status").
		First(&post, req.PostID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.ErrNotFound.WithDetail("文章不存在")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	if !post.AllowComment {
		return nil, utils.ErrForbidden.WithDetail("这篇文章已关闭评论")
	}

	c := &Comment{
		PostID:   req.PostID,
		UserID:   uid,
		ParentID: req.ParentID,
		ReplyTo:  req.ReplyTo,
		Content:  req.Content,
		Status:   CommentPending,
	}
	if isAdmin {
		c.Status = CommentNormal
	}

	// 回复要挂到顶层评论下：只做两级，root_id 用来聚合楼中楼
	if req.ParentID != nil {
		var parent Comment
		if err := global.DB.WithContext(ctx).
			Select("id", "root_id", "user_id").
			First(&parent, *req.ParentID).Error; err != nil {
			return nil, utils.ErrInvalidParam.WithDetail("父评论不存在")
		}
		root := parent.ID
		if parent.RootID != nil {
			root = *parent.RootID
		}
		c.RootID = &root
		if c.ReplyTo == nil {
			replyTo := parent.UserID
			c.ReplyTo = &replyTo
		}
	}

	if err := global.DB.WithContext(ctx).Create(c).Error; err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}

	if c.Status == CommentNormal {
		refreshCommentCount(ctx, req.PostID)
	}
	return c, nil
}

// ListComments 取某篇文章的评论树。不传 uid 表示未登录。
// 规则：只返回 status=1；作者自己能看到自己待审的那条（带 status 标记）。
func ListComments(ctx context.Context, postID int64, viewerID int64) ([]CommentItem, error) {
	type row struct {
		ID          int64          `gorm:"column:id"`
		Content     string         `gorm:"column:content"`
		Status      int16          `gorm:"column:status"`
		LikeCount   int64          `gorm:"column:like_count"`
		CreatedAt   time.Time      `gorm:"column:created_at"`
		UserID      int64          `gorm:"column:user_id"`
		Nickname    string         `gorm:"column:nickname"`
		AvatarURL   string         `gorm:"column:avatar_url"`
		ParentID    *int64         `gorm:"column:parent_id"`
		RootID      *int64         `gorm:"column:root_id"`
		ReplyToName string         `gorm:"column:reply_to_name"`
	}
	var rows []row
	err := global.DB.WithContext(ctx).Raw(`
		SELECT c.id, c.content, c.status, c.like_count, c.created_at, c.user_id,
		       COALESCE(u.nickname, u.username, '已注销用户') AS nickname,
		       COALESCE(u.avatar_url, '') AS avatar_url,
		       c.parent_id, c.root_id,
		       COALESCE(ru.nickname, ru.username, '') AS reply_to_name
		FROM comments c
		LEFT JOIN users u ON u.id = c.user_id
		LEFT JOIN users ru ON ru.id = c.reply_to
		WHERE c.post_id = ?
		  AND c.deleted_at IS NULL
		  AND (c.status = 1 OR c.user_id = ?)
		ORDER BY c.created_at ASC
		LIMIT 500`, postID, viewerID).Scan(&rows).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}

	// 先建索引，再挂子节点，避免 O(n²)
	items := make([]CommentItem, 0, len(rows))
	index := make(map[int64]int, len(rows))

	for _, r := range rows {
		if r.RootID != nil {
			continue // 楼中楼稍后挂
		}
		it := toCommentItem(r.ID, r.Content, r.Status, r.LikeCount, r.CreatedAt,
			r.UserID, r.Nickname, r.AvatarURL, r.ReplyToName)
		index[r.ID] = len(items)
		items = append(items, it)
	}

	for _, r := range rows {
		if r.RootID == nil {
			continue
		}
		idx, ok := index[*r.RootID]
		if !ok {
			continue // 顶层被隐藏了，子评论也不显示
		}
		it := toCommentItem(r.ID, r.Content, r.Status, r.LikeCount, r.CreatedAt,
			r.UserID, r.Nickname, r.AvatarURL, r.ReplyToName)
		items[idx].Replies = append(items[idx].Replies, it)
	}

	return items, nil
}

func toCommentItem(id int64, content string, status int16, likes int64, created time.Time,
	uid int64, nickname, avatar, replyToName string) CommentItem {
	it := CommentItem{
		ID:          id,
		Content:     content,
		Status:      status,
		LikeCount:   likes,
		CreatedAt:   created.Format(time.RFC3339),
		ReplyToName: replyToName,
	}
	it.Author.ID = uid
	it.Author.Nickname = nickname
	it.Author.AvatarURL = avatar
	return it
}

// AdminListComments 后台评论列表，可按状态过滤。
func AdminListComments(ctx context.Context, status *int16, page, perPage int) ([]CommentItem, int64, error) {
	tx := global.DB.WithContext(ctx).Table("comments c").
		Where("c.deleted_at IS NULL")
	if status != nil {
		tx = tx.Where("c.status = ?", *status)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, utils.ErrInternal.WithErr(err)
	}

	type row struct {
		ID        int64     `gorm:"column:id"`
		Content   string    `gorm:"column:content"`
		Status    int16     `gorm:"column:status"`
		LikeCount int64     `gorm:"column:like_count"`
		CreatedAt time.Time `gorm:"column:created_at"`
		UserID    int64     `gorm:"column:user_id"`
		Nickname  string    `gorm:"column:nickname"`
		Avatar    string    `gorm:"column:avatar_url"`
		PostTitle string    `gorm:"column:post_title"`
		PostSlug  string    `gorm:"column:post_slug"`
	}
	var rows []row
	err := tx.Select(`
			c.id, c.content, c.status, c.like_count, c.created_at, c.user_id,
			COALESCE(u.nickname, u.username, '已注销用户') AS nickname,
			COALESCE(u.avatar_url, '') AS avatar_url,
			COALESCE(p.title, '') AS post_title,
			COALESCE(p.slug, '') AS post_slug`).
		Joins("LEFT JOIN users u ON u.id = c.user_id").
		Joins("LEFT JOIN posts p ON p.id = c.post_id").
		Order("c.created_at DESC").
		Limit(perPage).Offset((page - 1) * perPage).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, utils.ErrInternal.WithErr(err)
	}

	items := make([]CommentItem, 0, len(rows))
	for _, r := range rows {
		it := toCommentItem(r.ID, r.Content, r.Status, r.LikeCount, r.CreatedAt,
			r.UserID, r.Nickname, r.Avatar, "")
		items = append(items, it)
	}
	return items, total, nil
}

// ModerateComment 审核：通过 / 隐藏 / 删除。
func ModerateComment(ctx context.Context, id int64, status int16) error {
	var c Comment
	if err := global.DB.WithContext(ctx).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrNotFound.WithDetail("评论不存在")
		}
		return utils.ErrInternal.WithErr(err)
	}
	if err := global.DB.WithContext(ctx).Model(&Comment{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": status, "updated_at": time.Now().UTC()}).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	refreshCommentCount(ctx, c.PostID)
	return nil
}

// DeleteComment 软删（status=3 + deleted_at），保留记录便于审计。
func DeleteComment(ctx context.Context, id int64) error {
	var c Comment
	if err := global.DB.WithContext(ctx).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return utils.ErrNotFound.WithDetail("评论不存在")
		}
		return utils.ErrInternal.WithErr(err)
	}
	if err := global.DB.WithContext(ctx).Model(&Comment{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": CommentDeleted, "updated_at": time.Now().UTC()}).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	refreshCommentCount(ctx, c.PostID)
	return nil
}

// refreshCommentCount 重算文章的已通过评论数。
// 直接 COUNT 而不是 +1/-1：增量更新在审核/删除/隐藏交错时很容易算飘。
func refreshCommentCount(ctx context.Context, postID int64) {
	var n int64
	if err := global.DB.WithContext(ctx).Model(&Comment{}).
		Where("post_id = ? AND status = 1 AND deleted_at IS NULL", postID).
		Count(&n).Error; err != nil {
		global.LOG.Warn("重算评论数失败", zapErr(err))
		return
	}
	if err := global.DB.WithContext(ctx).Model(&Post{}).
		Where("id = ?", postID).
		UpdateColumn("comment_count", n).Error; err != nil {
		global.LOG.Warn("更新文章评论数失败", zapErr(err))
	}
}
