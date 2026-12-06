package models

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"ownblog/global"
	"ownblog/utils"
)

// User 对应 users 表。基础字段来自 BaseModel（id / 时间戳 / 软删 / 审计操作人）。
type User struct {
	BaseModel
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	Nickname     string     `json:"nickname"`
	AvatarURL    string     `json:"avatarUrl"`
	Bio          string     `json:"bio"`
	Website      string     `json:"website"`
	Github       string     `json:"github"`
	Status       int16      `json:"status"`
	LastLoginAt  *time.Time `json:"lastLoginAt"`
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

// CreateUser 创建注册用户，并绑定 reader 角色。
// 用户名/邮箱的唯一性由 uk_users_username / uk_users_email 兜底：
// 应用层判断在并发下必然穿透，唯一索引是最后一道。
func CreateUser(ctx context.Context, req *RegisterRequest) (*User, error) {
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

	u := &User{
		Username:     req.Username,
		Email:        strings.ToLower(req.Email),
		PasswordHash: hash,
		Nickname:     nickname,
		Status:       1, // 1 = 正常；将来开邮箱验证时再改成 2 待激活
	}

	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(u).Error; err != nil {
			return err
		}
		return tx.Exec(`
			INSERT INTO user_roles (user_id, role_id)
			SELECT ?, id FROM roles WHERE code = 'reader'
			ON CONFLICT DO NOTHING`, u.ID).Error
	})
	if err != nil {
		if utils.IsUniqueViolation(err) {
			return nil, utils.ErrConflict.WithDetail(conflictMessage(err))
		}
		return nil, utils.ErrInternal.WithErr(err)
	}
	return u, nil
}

// conflictMessage 用约束名区分是用户名还是邮箱撞了。
// 分不清时给一句合并提示，不暴露到底是哪一项——避免被用来探测已有账号。
func conflictMessage(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case strings.Contains(pgErr.ConstraintName, "email"):
			return "该邮箱已被注册"
		case strings.Contains(pgErr.ConstraintName, "username"):
			return "该用户名已被使用"
		}
	}
	return "用户名或邮箱已被使用"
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
func TouchLogin(ctx context.Context, userID int64) {
	if err := global.DB.WithContext(ctx).Model(&User{}).
		Where("id = ?", userID).
		UpdateColumn("last_login_at", time.Now().UTC()).Error; err != nil {
		global.LOG.Warn("更新登录时间失败", zapErr(err))
	}
}

// PermissionsOf 取用户的权限码集合。每次从库里取，保证改了角色立即生效。
func PermissionsOf(ctx context.Context, userID int64) ([]string, error) {
	var codes []string
	err := global.DB.WithContext(ctx).Raw(`
		SELECT DISTINCT p.code
		FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = ?`, userID).Scan(&codes).Error
	if err != nil {
		return nil, utils.ErrInternal.WithErr(err)
	}
	return codes, nil
}

// HasPerm 判断是否拥有某个权限码。
func HasPerm(ctx context.Context, userID int64, code string) bool {
	if userID == 0 {
		return false
	}
	var exists bool
	err := global.DB.WithContext(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1 FROM user_roles ur
			JOIN role_permissions rp ON rp.role_id = ur.role_id
			JOIN permissions p ON p.id = rp.permission_id
			WHERE ur.user_id = ? AND p.code = ?
		)`, userID, code).Scan(&exists).Error
	return err == nil && exists
}

// IsSuperAdmin 是否超管。用于"能不能改别人的东西"这类判断。
// 为什么不复用 post:update：editor 也有这个码，但只能改自己名下的。
func IsSuperAdmin(ctx context.Context, userID int64) bool {
	if userID == 0 {
		return false
	}
	var ok bool
	err := global.DB.WithContext(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1 FROM user_roles ur
			JOIN roles r ON r.id = ur.role_id
			WHERE ur.user_id = ? AND r.code = 'super_admin'
		)`, userID).Scan(&ok).Error
	return err == nil && ok
}
