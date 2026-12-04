package models

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"ownblog/global"
	"ownblog/utils"
)

// SkillItem 是技术栈出参。category 直接带出来，前端不用再关联一次。
type SkillItem struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Icon        string  `json:"icon"`
	Level       int16   `json:"level"`
	Years       float64 `json:"years"`
	Description string  `json:"description"`
	EvidenceURL string  `json:"evidenceUrl"`
	Category    string  `json:"category"`
	Sort        int     `json:"sort"`
}

// ListSkills 按分类 sort、再按条目 sort 排序。
// 排序在数据库做，前端别自己排——否则加一条就要改前端。
func ListSkills(ctx context.Context) ([]SkillItem, error) {
	var rows []SkillItem
	err := global.DB.WithContext(ctx).Raw(`
		SELECT s.id, s.name, s.icon, s.level, s.years, s.description,
		       s.evidence_url AS evidence_url, c.name AS category, s.sort
		FROM skills s
		JOIN skill_categories c ON c.id = s.category_id
		WHERE s.is_visible = true
		ORDER BY c.sort ASC, s.sort ASC, s.id ASC`).Scan(&rows).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	if rows == nil {
		rows = []SkillItem{}
	}
	return rows, nil
}

// ProjectItem 是作品卡出参（不含正文）。
type ProjectItem struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Summary     string     `json:"summary"`
	CoverURL    string     `json:"coverUrl"`
	Role        string     `json:"role"`
	TechStack   string     `json:"techStack"`
	RepoURL     string     `json:"repoUrl"`
	DemoURL     string     `json:"demoUrl"`
	IsFeatured  bool       `json:"isFeatured"`
	StartedAt   *time.Time `json:"startedAt"`
	EndedAt     *time.Time `json:"endedAt"`
}

// ListProjects 列作品。onlyFeatured=true 时只返回标了「重点」的（首页用）。
func ListProjects(ctx context.Context, onlyFeatured bool) ([]ProjectItem, error) {
	tx := global.DB.WithContext(ctx).
		Where("status = 1 AND deleted_at IS NULL")
	if onlyFeatured {
		tx = tx.Where("is_featured = true")
	}

	var rows []ProjectItem
	// 结构体名推导不出表名（ProjectItem → project_items），必须显式指定
	err := tx.Table("projects").Order("sort ASC, id DESC").Limit(50).Find(&rows).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	if rows == nil {
		rows = []ProjectItem{}
	}
	return rows, nil
}

// ProjectDetail 作品详情，带渲染好的正文。
type ProjectDetail struct {
	ProjectItem
	ContentHTML string `json:"contentHtml"`
}

// GetProject 按 slug 取作品详情。
func GetProject(ctx context.Context, slug string) (*ProjectDetail, error) {
	var p struct {
		ProjectItem
		ContentMD   string `gorm:"column:content_md"`
		ContentHTML string `gorm:"column:content_html"`
	}
	err := global.DB.WithContext(ctx).Raw(`
		SELECT id, slug, name, summary, cover_url, role, tech_stack, repo_url, demo_url,
		       is_featured, started_at, ended_at, content_md,
		       '' AS content_html
		FROM projects
		WHERE slug = ? AND status = 1 AND deleted_at IS NULL
		LIMIT 1`, slug).Scan(&p).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	if p.ID == 0 {
		return nil, utils.ErrNotFound.WithDetail("作品不存在")
	}

	html, err := RenderMarkdown(p.ContentMD)
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	return &ProjectDetail{ProjectItem: p.ProjectItem, ContentHTML: html}, nil
}

// InterestItem 是爱好/音乐出参。
type InterestItem struct {
	ID       int64  `json:"id"`
	Category string `json:"category"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	CoverURL string `json:"coverUrl"`
	Note     string `json:"note"`
	LinkURL  string `json:"linkUrl"`
}

// ListInterests 按分类取爱好。category 为空则返回全部。
func ListInterests(ctx context.Context, category string) ([]InterestItem, error) {
	tx := global.DB.WithContext(ctx).Model(&InterestItem{}).
		Where("is_visible = true")
	if category != "" {
		tx = tx.Where("category = ?", category)
	}

	var rows []InterestItem
	// 表名不是结构体名推导出来的，显式指定
	err := tx.Table("interests").Order("sort ASC, id ASC").Limit(50).Find(&rows).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	if rows == nil {
		rows = []InterestItem{}
	}
	return rows, nil
}

// FindInterest 单条查询，后台用。
func FindInterest(ctx context.Context, id int64) (*InterestItem, error) {
	var it InterestItem
	err := global.DB.WithContext(ctx).Table("interests").Where("id = ?", id).First(&it).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.ErrNotFound.WithDetail("条目不存在")
	}
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	return &it, nil
}
