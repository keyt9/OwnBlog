package models

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"ownblog/global"
	"ownblog/utils"
)

// User 对应 users 表。
type User struct {
	ID           int64          `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"column:username" json:"username"`
	Email        string         `gorm:"column:email" json:"email"`
	PasswordHash string         `gorm:"column:password_hash" json:"-"`
	Nickname     string         `gorm:"column:nickname" json:"nickname"`
	AvatarURL    string         `gorm:"column:avatar_url" json:"avatarUrl"`
	Bio          string         `gorm:"column:bio" json:"bio"`
	Website      string         `gorm:"column:website" json:"website"`
	Github       string         `gorm:"column:github" json:"github"`
	Status       int16          `gorm:"column:status" json:"status"`
	LastLoginAt  *time.Time     `gorm:"column:last_login_at" json:"lastLoginAt"`
	CreatedAt    time.Time      `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt    time.Time      `gorm:"column:updated_at" json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at" json:"-"`
}

func (User) TableName() string { return "users" }

// PublicUser 是出参用的裁剪结构，绝不把 password_hash 带出去。
type PublicUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatarUrl"`
	Bio       string `json:"bio"`
	Github    string `json:"github"`
	Website   string `json:"website"`
}

// ToPublic 裁剪为公开字段。
func (u *User) ToPublic() PublicUser {
	return PublicUser{
		ID: u.ID, Username: u.Username, Nickname: u.Nickname,
		AvatarURL: u.AvatarURL, Bio: u.Bio, Github: u.Github, Website: u.Website,
	}
}

// FindUserByAccount 支持用户名或邮箱登录。
func FindUserByAccount(ctx context.Context, account string) (*User, error) {
	var u User
	err := global.DB.WithContext(ctx).
		Where("lower(username) = lower(?) OR lower(email) = lower(?)", account, account).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.ErrUnauthorized.WithDetail("账号或密码错误")
	}
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	return &u, nil
}

// TouchLogin 记录最后登录时间，失败不影响登录本身。
func TouchLogin(ctx context.Context, uid int64) {
	if err := global.DB.WithContext(ctx).Model(&User{}).
		Where("id = ?", uid).
		UpdateColumn("last_login_at", time.Now().UTC()).Error; err != nil {
		global.LOG.Warn("更新登录时间失败", zapErr(err))
	}
}

// PermissionsOf 取用户的权限码集合。每次从库里取，保证改了角色立即生效。
func PermissionsOf(ctx context.Context, uid int64) ([]string, error) {
	var codes []string
	err := global.DB.WithContext(ctx).Raw(`
		SELECT DISTINCT p.code
		FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = ?`, uid).Scan(&codes).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	return codes, nil
}

// HasPerm 判断是否拥有某个权限码。
func HasPerm(ctx context.Context, uid int64, code string) bool {
	if uid == 0 {
		return false
	}
	var exists bool
	err := global.DB.WithContext(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1 FROM user_roles ur
			JOIN role_permissions rp ON rp.role_id = ur.role_id
			JOIN permissions p ON p.id = rp.permission_id
			WHERE ur.user_id = ? AND p.code = ?
		)`, uid, code).Scan(&exists).Error
	return err == nil && exists
}

// IsSuperAdmin 是否超管。用于"能不能改别人的东西"这类判断。
// 为什么不复用 post:update：editor 也有这个码，但只能改自己名下的。
func IsSuperAdmin(ctx context.Context, uid int64) bool {
	if uid == 0 {
		return false
	}
	var ok bool
	err := global.DB.WithContext(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1 FROM user_roles ur
			JOIN roles r ON r.id = ur.role_id
			WHERE ur.user_id = ? AND r.code = 'super_admin'
		)`, uid).Scan(&ok).Error
	return err == nil && ok
}
