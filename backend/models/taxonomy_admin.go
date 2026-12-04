package models

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"

	"ownblog/global"
	"ownblog/utils"
)

// CategoryReq / TagReq 是分类与标签的写入入参。
type CategoryReq struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

type TagReq struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// slugFromName 把名字转成 slug。中文没有可靠音译，退化成随机后缀，
// 让用户之后自己改成有意义的英文。
func slugFromName(name, prefix string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_' || r == '/':
			b.WriteRune('-')
		}
		if b.Len() >= 30 {
			break
		}
	}
	clean := strings.Trim(b.String(), "-")
	if clean != "" {
		return clean
	}
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return prefix + "-" + hex.EncodeToString(buf)
}

// CreateCategory 建分类。
func CreateCategory(ctx context.Context, req *CategoryReq) (*Category, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, utils.ErrInvalidParam.WithDetail("名称不能为空")
	}
	if len([]rune(req.Name)) > 40 {
		return nil, utils.ErrInvalidParam.WithDetail("名称最多 40 字")
	}

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = slugFromName(req.Name, "cat")
	}
	if !utils.IsValidSlug(slug) {
		return nil, utils.ErrInvalidParam.WithDetail("slug 只能用小写字母、数字、连字符")
	}

	c := &Category{Name: req.Name, Slug: slug, Description: req.Description, Sort: req.Sort}
	if err := global.DB.WithContext(ctx).Create(c).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail("slug「" + slug + "」已被占用")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	return c, nil
}

// UpdateCategory 改分类。
func UpdateCategory(ctx context.Context, req *CategoryReq) error {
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
	if err := global.DB.WithContext(ctx).Model(&Category{}).
		Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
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
		return utils.ErrConflict.WithDetail("还有 " + itoa(n) + " 篇文章在这个分类下，先移走再删")
	}
	if err := global.DB.WithContext(ctx).Delete(&Category{}, id).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// CreateTag 建标签。
func CreateTag(ctx context.Context, req *TagReq) (*Tag, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, utils.ErrInvalidParam.WithDetail("名称不能为空")
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = slugFromName(req.Name, "tag")
	}
	if !utils.IsValidSlug(slug) {
		return nil, utils.ErrInvalidParam.WithDetail("slug 只能用小写字母、数字、连字符")
	}

	t := &Tag{Name: req.Name, Slug: slug}
	if err := global.DB.WithContext(ctx).Create(t).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail("标签「" + req.Name + "」或其 slug 已存在")
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	return t, nil
}

// UpdateTag 改标签。
func UpdateTag(ctx context.Context, req *TagReq) error {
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
	if err := global.DB.WithContext(ctx).Model(&Tag{}).
		Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
			return utils.ErrConflict.WithDetail("slug 已被占用")
		}
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// DeleteTag 删标签，同时清掉关联（post_tags 有外键级联）。
func DeleteTag(ctx context.Context, id int64) error {
	if err := global.DB.WithContext(ctx).Delete(&Tag{}, id).Error; err != nil {
		return utils.ErrInternal.WithErr(err)
	}
	return nil
}

// itoa 小工具，避免为了一个数字引入 strconv。
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
