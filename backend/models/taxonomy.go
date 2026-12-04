package models

import (
	"context"
	"time"

	"gorm.io/gorm"

	"ownblog/global"
)

// Category 分类（单层）。
type Category struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	Slug        string    `gorm:"column:slug" json:"slug"`
	Description string    `gorm:"column:description" json:"description"`
	Sort        int       `gorm:"column:sort" json:"sort"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (Category) TableName() string { return "categories" }

// Tag 标签。
type Tag struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"column:name" json:"name"`
	Slug      string    `gorm:"column:slug" json:"slug"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
}

func (Tag) TableName() string { return "tags" }

// Setting 站点配置，value 是 JSONB。
type Setting struct {
	Key         string    `gorm:"primaryKey;column:key" json:"key"`
	Value       string    `gorm:"column:value;type:jsonb" json:"value"`
	Description string    `gorm:"column:description" json:"description"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (Setting) TableName() string { return "settings" }

// ListCategories 取全部分类，按 sort 升序。
func ListCategories(ctx context.Context) ([]Category, error) {
	var rows []Category
	err := globalDB(ctx).Order("sort ASC, id ASC").Find(&rows).Error
	return rows, err
}

// ListTags 取全部标签。
func ListTags(ctx context.Context) ([]Tag, error) {
	var rows []Tag
	err := globalDB(ctx).Order("id ASC").Find(&rows).Error
	return rows, err
}

// GetSetting 读一条配置，找不到返回空字符串。
func GetSetting(ctx context.Context, key string) string {
	var s Setting
	if err := globalDB(ctx).Where("key = ?", key).First(&s).Error; err != nil {
		return ""
	}
	return s.Value
}

// globalDB 小helper，避免每个函数都写 global.DB.WithContext(ctx)。
func globalDB(ctx context.Context) *gorm.DB {
	return global.DB.WithContext(ctx)
}
