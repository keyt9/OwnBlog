package models

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// ⚠️ 命名约定：本项目使用 GORM 默认 NamingStrategy（没有 NameReplacer、没有 TablePrefix）。
// BaseModel / AuditFields 的字段靠默认规则推导成 id / created_at / updated_at / deleted_at /
// created_by / updated_by / deleted_by。若将来引入自定义命名策略，所有列映射会整体错位，
// 必须同步给这些字段加回显式 column tag，否则读写全乱。

// auditCtxKey 是写进 context.Context 的操作人 id 键。
// 用 models 包私有空结构体，既避免与 gin 的 utils.UserIDKey 混淆，也让 models 不依赖 gin。
type auditCtxKey struct{}

// WithAuditUID 把当前操作人 id 放进请求 context，供 model hook 读取。
// 中间件在认证成功后调用；userID<=0（未登录）时原样返回，不污染 context。
func WithAuditUID(ctx context.Context, userID int64) context.Context {
	if userID <= 0 {
		return ctx
	}
	return context.WithValue(ctx, auditCtxKey{}, userID)
}

// auditUserID 从 context 取操作人 id，取不到返回 nil（表示保持数据库当前值）。
func auditUserID(ctx context.Context) *int64 {
	if ctx == nil {
		return nil
	}
	if v, ok := ctx.Value(auditCtxKey{}).(int64); ok && v > 0 {
		return &v
	}
	return nil
}

// AuditFields 审计字段：给 6 张没有自增 id 的表用（复合主键 / 业务键 / 关联表）。
// 自带软删除，但刻意不加 id，也不改原有主键定义。
type AuditFields struct {
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	CreatedBy *int64         `json:"createdBy,omitempty"`
	UpdatedBy *int64         `json:"updatedBy,omitempty"`
	DeletedBy *int64         `json:"deletedBy,omitempty"`
}

// BaseModel 是 22 张有自增主键表的统一基础结构。
// 字段与标准 gorm.Model 等价（id / created_at / updated_at / deleted_at），额外带三个审计操作人。
//
// 为什么不直接嵌 gorm.Model：gorm.Model 的字段没有 json tag，直接嵌会让出参变成
// ID / CreatedAt / UpdatedAt，破坏前端依赖的 id / createdAt 小驼峰契约（本项目裁决 DTO 不抽包，
// 实体直接当响应体）。这里显式写出字段并带 json tag，既统一了基础结构，又不动接口契约。
type BaseModel struct {
	ID        int64          `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	CreatedBy *int64         `json:"createdBy,omitempty"`
	UpdatedBy *int64         `json:"updatedBy,omitempty"`
	DeletedBy *int64         `json:"deletedBy,omitempty"`
}

// BeforeCreate 自动记录创建人（创建时同步刷一遍 updated_by）。
func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if userID := auditUserID(tx.Statement.Context); userID != nil {
		b.CreatedBy = userID
		b.UpdatedBy = userID
	}
	return nil
}

// BeforeUpdate 自动记录更新人。
// 注意：GORM 的 Updates(map[string]any) 不会触发本 hook（没有模型实例），
// 这类更新由业务函数在 updates map 里显式写 updated_by，见 post_admin.go / taxonomy_admin.go。
func (b *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	if userID := auditUserID(tx.Statement.Context); userID != nil {
		b.UpdatedBy = userID
	}
	return nil
}

// BeforeDelete 尽力记录删除人。
// GORM 软删只更新 deleted_at，不读结构体其它字段；真正落 deleted_by 由 DeleteXxx 里的
// 显式 Updates 完成（见 post_admin.go 的 DeletePost）。这里保留 hook 作兜底，不依赖它。
func (b *BaseModel) BeforeDelete(tx *gorm.DB) error {
	if userID := auditUserID(tx.Statement.Context); userID != nil {
		b.DeletedBy = userID
	}
	return nil
}

// AuditFields 的 hook 与 BaseModel 行为一致，只是作用在无 id 表上。
func (a *AuditFields) BeforeCreate(tx *gorm.DB) error {
	if userID := auditUserID(tx.Statement.Context); userID != nil {
		a.CreatedBy = userID
		a.UpdatedBy = userID
	}
	return nil
}

func (a *AuditFields) BeforeUpdate(tx *gorm.DB) error {
	if userID := auditUserID(tx.Statement.Context); userID != nil {
		a.UpdatedBy = userID
	}
	return nil
}

func (a *AuditFields) BeforeDelete(tx *gorm.DB) error {
	if userID := auditUserID(tx.Statement.Context); userID != nil {
		a.DeletedBy = userID
	}
	return nil
}
