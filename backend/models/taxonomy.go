package models

import (
	"context"

	"ownblog/global"
)

// Category 分类（单层）。基础字段来自 BaseModel。
type Category struct {
	BaseModel
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

func (Category) TableName() string { return "categories" }

// Tag 标签。基础字段来自 BaseModel。
type Tag struct {
	BaseModel
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (Tag) TableName() string { return "tags" }

// Setting 站点配置，value 是 JSONB。
// 无自增 id（key 是业务主键），所以嵌 AuditFields 而不是 BaseModel：补审计与软删，但不强加 id。
type Setting struct {
	Key         string `gorm:"primaryKey" json:"key"`
	Value       string `gorm:"type:jsonb" json:"value"`
	Description string `json:"description"`
	AuditFields
}

func (Setting) TableName() string { return "settings" }

// ListCategories 取全部分类，按 sort 升序。
func ListCategories(ctx context.Context) ([]Category, error) {
	var rows []Category
	err := global.DB.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error
	return rows, err
}

// ListTags 取全部标签。
func ListTags(ctx context.Context) ([]Tag, error) {
	var rows []Tag
	err := global.DB.WithContext(ctx).Order("id ASC").Find(&rows).Error
	return rows, err
}

// GetSetting 读一条配置，找不到返回空字符串。
func GetSetting(ctx context.Context, key string) string {
	if global.DB == nil {
		return ""
	}
	var s Setting
	if err := global.DB.WithContext(ctx).Where("key = ?", key).First(&s).Error; err != nil {
		return ""
	}
	return s.Value
}
