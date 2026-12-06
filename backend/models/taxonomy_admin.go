package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ownblog/global"
	"ownblog/utils"
)

// CategoryRequest / TagRequest 是分类与标签的写入入参。
type CategoryRequest struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

type TagRequest struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// CreateCategory 建分类。
func CreateCategory(ctx context.Context, req *CategoryRequest) (*Category, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, utils.ErrInvalidParam.WithDetail("名称不能为空")
	}
	if len([]rune(req.Name)) > 40 {
		return nil, utils.ErrInvalidParam.WithDetail("名称最多 40 字")
	}

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = utils.SlugFromName(req.Name, "cat", false)
	}
	if !utils.IsValidSlug(slug) {
		return nil, utils.ErrInvalidParam.WithDetail("slug 只能用小写字母、数字、连字符")
	}

	c := &Category{Name: req.Name, Slug: slug, Description: req.Description, Sort: req.Sort}
	if err := global.DB.WithContext(ctx).Create(c).Error; err != nil {
		if utils.IsUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail("slug「" + slug + "」已被占用")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	return c, nil
}

// UpdateCategory 改分类。
func UpdateCategory(ctx context.Context, req *CategoryRequest) error {
	if req.ID <= 0 {
		return utils.ErrInvalidParam.WithDetail("id 不能为空")
	}
	updates := map[string]any{
		"name":        strings.TrimSpace(req.Name),
		"description": req.Description,
		"sort":        req.Sort,
	}
	if s := strings.TrimSpace(req.Slug); s != "" {
		if !utils.IsValidSlug(s) {
			return utils.ErrInvalidParam.WithDetail("slug 格式不合法")
		}
		updates["slug"] = s
	}
	updates["updated_at"] = time.Now().UTC()
	if userID := auditUserID(ctx); userID != nil {
		updates["updated_by"] = *userID
	}
	if err := global.DB.WithContext(ctx).Model(&Category{}).
		Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		if utils.IsUniqueViolation(err) {
			return utils.ErrConflict.WithDetail("slug 已被占用")
		}
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// DeleteCategory 删分类。有文章挂在这个分类下时拒绝，避免文章变成孤儿。
func DeleteCategory(ctx context.Context, id int64) error {
	var n int64
	if err := global.DB.WithContext(ctx).Model(&Post{}).
		Where("category_id = ? AND deleted_at IS NULL", id).Count(&n).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	if n > 0 {
		return utils.ErrConflict.WithDetail("还有 " + strconv.FormatInt(n, 10) + " 篇文章在这个分类下，先移走再删")
	}
	now := time.Now().UTC()
	updates := map[string]any{"deleted_at": now, "updated_at": now}
	if userID := auditUserID(ctx); userID != nil {
		updates["deleted_by"] = *userID
		updates["updated_by"] = *userID
	}
	if err := global.DB.WithContext(ctx).Model(&Category{}).
		Where("id = ? AND deleted_at IS NULL", id).Updates(updates).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// CreateTag 建标签。
func CreateTag(ctx context.Context, req *TagRequest) (*Tag, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, utils.ErrInvalidParam.WithDetail("名称不能为空")
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = utils.SlugFromName(req.Name, "tag", false)
	}
	if !utils.IsValidSlug(slug) {
		return nil, utils.ErrInvalidParam.WithDetail("slug 只能用小写字母、数字、连字符")
	}

	t := &Tag{Name: req.Name, Slug: slug}
	if err := global.DB.WithContext(ctx).Create(t).Error; err != nil {
		if utils.IsUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail("标签「" + req.Name + "」或其 slug 已存在")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	return t, nil
}

// UpdateTag 改标签。
func UpdateTag(ctx context.Context, req *TagRequest) error {
	if req.ID <= 0 {
		return utils.ErrInvalidParam.WithDetail("id 不能为空")
	}
	updates := map[string]any{"name": strings.TrimSpace(req.Name)}
	if s := strings.TrimSpace(req.Slug); s != "" {
		if !utils.IsValidSlug(s) {
			return utils.ErrInvalidParam.WithDetail("slug 格式不合法")
		}
		updates["slug"] = s
	}
	updates["updated_at"] = time.Now().UTC()
	if userID := auditUserID(ctx); userID != nil {
		updates["updated_by"] = *userID
	}
	if err := global.DB.WithContext(ctx).Model(&Tag{}).
		Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		if utils.IsUniqueViolation(err) {
			return utils.ErrConflict.WithDetail("slug 已被占用")
		}
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// DeleteTag 软删标签。post_tags 的关联行靠业务查询过滤，不在这里物理级联。
func DeleteTag(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	updates := map[string]any{"deleted_at": now, "updated_at": now}
	if userID := auditUserID(ctx); userID != nil {
		updates["deleted_by"] = *userID
		updates["updated_by"] = *userID
	}
	if err := global.DB.WithContext(ctx).Model(&Tag{}).
		Where("id = ? AND deleted_at IS NULL", id).Updates(updates).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}
